// This source file is part of the Packet Guardian project.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stores

import (
	"database/sql"
	"errors"

	"github.com/packet-guardian/packet-guardian/src/common"
	"github.com/packet-guardian/packet-guardian/src/nac"
)

var appRuleSetStore NACRuleSetStore

type NACRuleSetStore interface {
	GetNames() ([]string, error)
	Get(name string) (*nac.RuleSet, error)
	GetByID(id int) (*nac.RuleSet, error)
	GetAll() ([]*nac.RuleSet, error)
	Save(p *nac.RuleSet) error
	Delete(p *nac.RuleSet) error
}

type ruleSetStore struct {
	e *common.Environment
}

func newRuleSetStore(e *common.Environment) *ruleSetStore {
	return &ruleSetStore{
		e: e,
	}
}

func GetRuleSetStore(e *common.Environment) NACRuleSetStore {
	if appRuleSetStore == nil {
		appRuleSetStore = newRuleSetStore(e)
	}
	return appRuleSetStore
}

func (s *ruleSetStore) Get(name string) (*nac.RuleSet, error) {
	sql := `WHERE "name" = ?`
	rulesets, err := s.getFromDatabase(sql, name)
	if len(rulesets) == 0 {
		return nil, err
	}
	return rulesets[0], nil
}

func (s *ruleSetStore) GetByID(id int) (*nac.RuleSet, error) {
	sql := `WHERE "id" = ?`
	rulesets, err := s.getFromDatabase(sql, id)
	if len(rulesets) == 0 {
		return nil, err
	}
	return rulesets[0], nil
}

func (s *ruleSetStore) GetNames() ([]string, error) {
	sqlstmt := `SELECT "name" FROM "nac_ruleset"`

	rows, err := s.e.DB.Query(sqlstmt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rulesets := []string{}
	for rows.Next() {
		var name string

		err := rows.Scan(&name)
		if err != nil {
			return nil, err
		}
		rulesets = append(rulesets, name)
	}

	return rulesets, nil
}

func (s *ruleSetStore) GetAll() ([]*nac.RuleSet, error) {
	return s.getFromDatabase("")
}

func (s *ruleSetStore) getFromDatabase(where string, values ...interface{}) ([]*nac.RuleSet, error) {
	sqlstmt := `SELECT "id", "name" FROM "nac_ruleset" ` + where

	rows, err := s.e.DB.Query(sqlstmt, values...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rulesets := []*nac.RuleSet{}
	for rows.Next() {
		var id int
		var name string

		err := rows.Scan(&id, &name)
		if err != nil {
			continue
		}
		rulesets = append(rulesets, &nac.RuleSet{
			ID:   id,
			Name: name,
		})
	}

	for _, ruleset := range rulesets {
		rules, err := s.getRules(ruleset.ID)
		if err != nil {
			return nil, err
		}
		ruleset.Rules = rules
	}
	return rulesets, nil
}

func (s *ruleSetStore) getRules(id int) ([]*nac.Rule, error) {
	sqlstmt := `SELECT
			"nr"."id",
			"nr"."all",
			"nr"."accept",
			"nc"."lh",
			"nc"."rh",
			"nc"."op",
			"np"."name" AS "policy_name"
		FROM
			"nac_rule" AS "nr"
		LEFT JOIN "nac_rule_cond" AS "nc"
			ON "nr"."id" = "nc"."rule_id"
		LEFT JOIN "nac_policy" AS "np"
			ON "nr"."policy_id" = "np"."id"
		WHERE "ruleset_id" = ?
		ORDER BY "ruleset_id" ASC, "nr"."order" ASC, "nc"."order" ASC;`

	rows, err := s.e.DB.Query(sqlstmt, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rules := []*nac.Rule{}
	var currRule *nac.Rule

	for rows.Next() {
		var rule_id int
		var rule_all int
		var rule_accept int
		var cond_lh sql.NullString
		var cond_rh sql.NullString
		var cond_op sql.NullString
		var policy_name sql.NullString

		err := rows.Scan(
			&rule_id,
			&rule_all,
			&rule_accept,
			&cond_lh,
			&cond_rh,
			&cond_op,
			&policy_name,
		)
		if err != nil {
			continue
		}

		if currRule != nil && currRule.ID != rule_id {
			rules = append(rules, currRule)
		}

		if currRule == nil || currRule.ID != rule_id {
			condType := "all"
			if rule_all == 0 {
				condType = "any"
			}

			currRule = &nac.Rule{
				ID:     rule_id,
				Accept: rule_accept == 1,
				Condition: &nac.ConditionSet{
					Type:       condType,
					Conditions: []*nac.SimpleCondition{},
				},
			}

			if policy_name.Valid {
				currRule.Policies = []string{policy_name.String}
			}
		}

		if cond_lh.Valid {
			currRule.Condition.Conditions = append(
				currRule.Condition.Conditions,
				&nac.SimpleCondition{
					Op: cond_op.String,
					Lh: cond_lh.String,
					Rh: cond_rh.String,
				})
		}
	}

	return append(rules, currRule), nil
}

func (s *ruleSetStore) Save(p *nac.RuleSet) error {
	if p.ID == 0 {
		return s.saveNew(p)
	}
	return s.updateExisting(p)
}

func (s *ruleSetStore) updateExisting(p *nac.RuleSet) error {
	sql := `UPDATE "nac_ruleset" SET "name" = ? WHERE "id" = ?`

	_, err := s.e.DB.Exec(
		sql,
		p.Name,
		p.ID,
	)
	if err != nil {
		return err
	}
	return s.insertRules(p)
}

func (s *ruleSetStore) saveNew(p *nac.RuleSet) error {
	if p.Name == "" {
		return errors.New("Rule set must have a name")
	}

	sql := `INSERT INTO "nac_ruleset" ("name") VALUES (?)`

	result, err := s.e.DB.Exec(
		sql,
		p.Name,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	p.ID = int(id)
	return s.insertRules(p)
}

func (s *ruleSetStore) insertRules(p *nac.RuleSet) error {
	if p.ID == 0 {
		return errors.New("Rule set must have an ID")
	}

	sqlstmt := `INSERT INTO "nac_rule"
			("id", "ruleset_id", "order", "all", "accept", "policy_id")
		VALUES
			(?,?,?,?,?,
			(SELECT "id" FROM "nac_policy" WHERE "name" = ?))
		ON DUPLICATE KEY UPDATE
			"ruleset_id" = ?,
			"order" = ?,
			"all" = ?,
			"accept" = ?,
			"policy_id" = (SELECT "id" FROM "nac_policy" WHERE "name" = ?)`

	for i, rule := range p.Rules {
		id := sql.NullInt32{}
		if rule.ID > 0 {
			id.Int32 = int32(rule.ID)
			id.Valid = true
		}

		all := 1
		if rule.Condition.Type == "any" {
			all = 0
		}

		accept := 1
		if !rule.Accept {
			accept = 0
		}

		policyName := ""
		if len(rule.Policies) > 0 {
			policyName = rule.Policies[0]
		}

		result, err := s.e.DB.Exec(
			sqlstmt,
			id,
			p.ID,
			i,
			all,
			accept,
			policyName,
			p.ID,
			i,
			all,
			accept,
			policyName,
		)
		if err != nil {
			return err
		}

		lastID, err := result.LastInsertId()
		if err != nil {
			return err
		}

		if lastID > 0 {
			rule.ID = int(lastID)
		}

		if err := s.insertRuleConditions(rule); err != nil {
			return err
		}
	}

	sqlstmt = `DELETE FROM "nac_rule" WHERE "ruleset_id" = ? AND "order" >= ?`
	_, err := s.e.DB.Exec(sqlstmt, p.ID, len(p.Rules))
	return err
}

func (s *ruleSetStore) insertRuleConditions(p *nac.Rule) error {
	if p.ID == 0 {
		return errors.New("Rule must have an ID")
	}

	sqlstmt := `INSERT INTO "nac_rule_cond"
			("rule_id", "order", "lh", "rh", "op")
		VALUES
			(?,?,?,?,?)
		ON DUPLICATE KEY UPDATE
			"rule_id" = ?,
			"order" = ?,
			"lh" = ?,
			"rh" = ?,
			"op" = ?`

	for i, condition := range p.Condition.Conditions {
		_, err := s.e.DB.Exec(
			sqlstmt,
			p.ID,
			i,
			condition.Lh,
			condition.Rh,
			condition.Op,
			p.ID,
			i,
			condition.Lh,
			condition.Rh,
			condition.Op,
		)
		if err != nil {
			return err
		}
	}

	sqlstmt = `DELETE FROM "nac_rule_cond" WHERE "rule_id" = ? AND "order" >= ?`
	_, err := s.e.DB.Exec(sqlstmt, p.ID, len(p.Condition.Conditions))
	return err
}
func (s *ruleSetStore) Delete(p *nac.RuleSet) error {
	sql := `DELETE FROM "nac_ruleset" WHERE "id" = ?`
	_, err := s.e.DB.Exec(sql, p.ID)
	return err
}
