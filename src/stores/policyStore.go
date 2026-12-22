// This source file is part of the Packet Guardian project.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stores

import (
	"errors"

	"github.com/packet-guardian/packet-guardian/src/common"
	"github.com/packet-guardian/packet-guardian/src/nac"
)

var appPolicyStore NACPolicyStore

type NACPolicyStore interface {
	GetPolicyNames() ([]string, error)
	GetPolicy(name string) (*nac.Policy, error)
	GetPolicyByID(id int) (*nac.Policy, error)
	GetAllPolicies() ([]*nac.Policy, error)
	Save(p *nac.Policy) error
	Delete(p *nac.Policy) error
}

type policyStore struct {
	e *common.Environment
}

func newPolicyStore(e *common.Environment) *policyStore {
	return &policyStore{
		e: e,
	}
}

func GetPolicyStore(e *common.Environment) NACPolicyStore {
	if appPolicyStore == nil {
		appPolicyStore = newPolicyStore(e)
	}
	return appPolicyStore
}

func (s *policyStore) GetPolicy(name string) (*nac.Policy, error) {
	sql := `WHERE "name" = ?`
	policies, err := s.getPoliciesFromDatabase(sql, name)
	if len(policies) == 0 {
		return nil, err
	}
	return policies[0], nil
}

func (s *policyStore) GetPolicyByID(id int) (*nac.Policy, error) {
	sql := `WHERE "id" = ?`
	policies, err := s.getPoliciesFromDatabase(sql, id)
	if len(policies) == 0 {
		return nil, err
	}
	return policies[0], nil
}

func (s *policyStore) GetPolicyNames() ([]string, error) {
	sqlstmt := `SELECT "name" FROM "nac_policy"`

	rows, err := s.e.DB.Query(sqlstmt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	policies := []string{}
	for rows.Next() {
		var name string

		err := rows.Scan(&name)
		if err != nil {
			return nil, err
		}
		policies = append(policies, name)
	}

	return policies, nil
}

func (s *policyStore) GetAllPolicies() ([]*nac.Policy, error) {
	return s.getPoliciesFromDatabase("")
}

func (s *policyStore) getPoliciesFromDatabase(where string, values ...interface{}) ([]*nac.Policy, error) {
	sqlstmt := `SELECT "id", "name" FROM "nac_policy" ` + where

	rows, err := s.e.DB.Query(sqlstmt, values...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	policies := []*nac.Policy{}
	for rows.Next() {
		var id int
		var name string

		err := rows.Scan(&id, &name)
		if err != nil {
			continue
		}
		policies = append(policies, &nac.Policy{
			ID:   id,
			Name: name,
		})
	}

	for _, policy := range policies {
		actions, err := s.getPoliciesActions(policy.ID)
		if err != nil {
			return nil, err
		}
		policy.Actions = actions
	}
	return policies, nil
}

func (s *policyStore) getPoliciesActions(id int) ([]*nac.Action, error) {
	sqlstmt := `SELECT "attr", "value" FROM "nac_policy_action" WHERE "policy_id" = ? ORDER BY "order" ASC`
	rows, err := s.e.DB.Query(sqlstmt, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	actions := []*nac.Action{}
	for rows.Next() {
		var attr string
		var value string

		err := rows.Scan(&attr, &value)
		if err != nil {
			continue
		}

		actions = append(actions, &nac.Action{
			Op:  "set",
			Arg: attr,
			Val: value,
		})
	}

	return actions, nil
}

func (s *policyStore) Save(p *nac.Policy) error {
	if p.ID == 0 {
		return s.saveNew(p)
	}
	return s.updateExisting(p)
}

func (s *policyStore) updateExisting(p *nac.Policy) error {
	sql := `UPDATE "nac_policy" SET "name" = ? WHERE "id" = ?`

	_, err := s.e.DB.Exec(
		sql,
		p.Name,
		p.ID,
	)
	if err != nil {
		return err
	}
	return s.insertPolicyActions(p)
}

func (s *policyStore) saveNew(p *nac.Policy) error {
	if p.Name == "" {
		return errors.New("Policy must have a name")
	}

	sql := `INSERT INTO "nac_policy" ("name") VALUES (?)`

	result, err := s.e.DB.Exec(
		sql,
		p.Name,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	p.ID = int(id)
	return s.insertPolicyActions(p)
}

func (s *policyStore) insertPolicyActions(p *nac.Policy) error {
	if p.ID == 0 {
		return errors.New("Policy must have an ID")
	}

	sql := `INSERT INTO "nac_policy_action"
			("policy_id","order","attr","value")
		VALUES
			(?,?,?,?)
		ON DUPLICATE KEY UPDATE
			"order" = ?, "attr" = ?, "value" = ?`

	for i, action := range p.Actions {
		_, err := s.e.DB.Exec(
			sql,
			p.ID,
			i,
			action.Arg,
			action.Val,
			i,
			action.Arg,
			action.Val,
		)
		if err != nil {
			return err
		}
	}

	sql = `DELETE FROM "nac_policy_action" WHERE "policy_id" = ? AND "order" >= ?`
	_, err := s.e.DB.Exec(sql, p.ID, len(p.Actions))

	return err
}

func (s *policyStore) Delete(p *nac.Policy) error {
	sql := `DELETE FROM "nac_policy" WHERE "id" = ?`
	_, err := s.e.DB.Exec(sql, p.ID)
	return err
}
