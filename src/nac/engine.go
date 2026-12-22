package nac

import (
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"

	"github.com/packet-guardian/packet-guardian/src/models"
)

// A PolicyEngine evaluates a list of rules and applies the attached policy if a rule matches the input data.
type PolicyEngine struct {
	Ruleset  *RuleSet  `json:"ruleset"`
	Policies PolicySet `json:"policies"`
}

func (e *PolicyEngine) Evaluate(device *models.Device, user *models.User, req RadiusReq) (RespAttributes, bool, error) {
	resp := NewRespAttributes()
	accept := false

	if e.Ruleset == nil {
		return resp, accept, nil
	}

	for _, rule := range e.Ruleset.Rules {
		if rule.Condition != nil {
			matches, err := rule.Condition.eval(device, user, req)
			if err != nil {
				return nil, false, err
			}

			if !matches {
				continue
			}
		}

		accept = rule.Accept

		if len(rule.Policies) == 0 {
			break
		}

		for _, rulepolicy := range rule.Policies {
			policy, exists := e.Policies[rulepolicy]
			if !exists {
				return nil, false, fmt.Errorf(`policy "%s" doesn't exist`, rulepolicy)
			}

			for _, action := range policy.Actions {
				switch action.Op {
				case "set":
					val, err := lookupAttribute(action.Val, device, user, req)
					if err != nil {
						return nil, false, err
					}
					resp.Set(action.Arg, val[0])
				}
			}
		}

		break
	}

	return resp, accept, nil
}

// A Rulset is the highest level within the engine.
// The Rules slice will be evaluated in order.
type RuleSet struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Rules []*Rule `json:"rules"`
}

// All Rules have a condition and a true or false action.
// A null Condition is the same as "if true"
type Rule struct {
	ID        int           `json:"id"`
	Condition *ConditionSet `json:"condition,omitempty"`
	Policies  []string      `json:"policies,omitempty"`
	Accept    bool          `json:"accept"`
}

type PolicySet map[string]*Policy

type Policy struct {
	ID      int       `json:"id"`
	Name    string    `json:"name"`
	Actions []*Action `json:"actions"`
}

// An Action is declarative telling the engine what to do next.
// Operations set, delete, and goto also imply continue.
type Action struct {
	Op  string `json:"op"`  // set
	Arg string `json:"arg"` // attribute name
	Val string `json:"val"` // [request, device, user].attribute OR "constant value"
}

/*

if (request.wired && custom.isPrinter && request.mab)

*/

type ConditionSet struct {
	Type       string             `json:"type"` // "any" or "all"
	Conditions []*SimpleCondition `json:"conditions"`
}

func (c *ConditionSet) eval(device *models.Device, user *models.User, req RadiusReq) (bool, error) {
	if c.Type == "" || c.Type == "all" {
		return c.evalAll(device, user, req)
	}

	if c.Type == "any" {
		return c.evalAny(device, user, req)
	}

	return false, nil
}

func (c *ConditionSet) evalAll(device *models.Device, user *models.User, req RadiusReq) (bool, error) {
	for _, cond := range c.Conditions {
		res, err := cond.eval(device, user, req)
		if err != nil {
			return false, err
		}
		if !res {
			return false, nil
		}
	}
	return true, nil
}

func (c *ConditionSet) evalAny(device *models.Device, user *models.User, req RadiusReq) (bool, error) {
	for _, cond := range c.Conditions {
		res, err := cond.eval(device, user, req)
		if err != nil {
			return false, err
		}
		if res {
			return true, nil
		}
	}
	return false, nil
}

// A Condition evaluates to true/false given a Device and Request.
type SimpleCondition struct {
	Op string `json:"op"`           // eq, ne, sw, ew, co, innet
	Lh string `json:"lh"`           // [request, device, use].attribute
	Rh string `json:"rh,omitempty"` // [request, device, user].attribute OR "constant value"
}

func (c *SimpleCondition) eval(device *models.Device, user *models.User, req RadiusReq) (bool, error) {
	if c == nil {
		return true, nil
	}

	lhv, err := lookupAttribute(c.Lh, device, user, req)
	if err != nil {
		return false, err
	}

	if c.Op == "has" {
		return len(lhv) > 0 && lhv[0] != "", nil
	}

	rhv, err := lookupAttribute(c.Rh, device, user, req)
	if err != nil {
		return false, err
	}

	switch c.Op {
	case "eq", "==":
		return lhv[0] == rhv[0], nil
	case "ne", "!=":
		return lhv[0] != rhv[0], nil
	case "sw", "startswith":
		return strings.HasPrefix(lhv[0], rhv[0]), nil
	case "ew", "endswith":
		return strings.HasSuffix(lhv[0], rhv[0]), nil
	case "co", "contains":
		if len(lhv) == 1 {
			return strings.Contains(lhv[0], rhv[0]), nil
		}
		return slices.Contains(lhv, rhv[0]), nil
	case "innet":
		ip1 := net.ParseIP(lhv[0])
		_, net1, err := net.ParseCIDR(rhv[0])
		if ip1 == nil {
			return false, errors.New("invalid lhv IP address")
		}
		if err != nil {
			return false, err
		}
		return net1.Contains(ip1), nil
	}
	return false, nil
}
