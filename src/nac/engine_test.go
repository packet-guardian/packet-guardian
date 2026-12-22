package nac

import (
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/packet-guardian/packet-guardian/src/models"
	"github.com/packet-guardian/packet-guardian/src/stores"
)

func TestEngine(t *testing.T) {
	userStore := stores.TestUserStore
	dev := &models.Device{
		ID:             10,
		MAC:            net.HardwareAddr([]byte{0x66, 0x22, 0x44, 0xe7, 0xac, 0x84}),
		Username:       "testuser",
		Description:    "",
		RegisteredFrom: net.ParseIP("10.1.1.3"),
		Platform:       "",
		Expires:        time.Now().Add(20 * time.Second),
		DateRegistered: time.Now().Add(-20 * time.Second),
		UserAgent:      "",
		blacklist:      &DummyBlock{block: false},
		LastSeen:       time.Now(),
		Flagged:        false,
		Notes:          "",
		Tags:           []string{"sodexo"},
		CustomProps: map[string]string{
			"vlan": "687",
		},
	}

	user := User{
		ID:        1,
		Username:  "testuser",
		blacklist: &DummyBlock{block: false},
	}

	attrs := RadiusReq{
		"Acct-Session-Id": Attribute{
			Type:  "string",
			Value: []any{"8O2.1x81990009000b4570"},
		},
		"Called-Station-Id": Attribute{
			Type:  "string",
			Value: []any{"f8-c1-16-5a-ac-00"},
		},
		"Calling-Station-Id": Attribute{
			Type:  "string",
			Value: []any{"66-22-44-e7-ac-84"},
		},
		"EAP-Key-Name": Attribute{
			Type:  "octets",
			Value: []any{"\x00"},
		},
		"Event-Timestamp": Attribute{
			Type:  "date",
			Value: []any{"Jul 15 2025 15:14:48 CDT"},
		},
		"NAS-IP-Address": Attribute{
			Type:  "ipaddr",
			Value: []any{"10.254.12.28"},
		},
		"NAS-Identifier": Attribute{
			Type:  "string",
			Value: []any{"Juniper_Test_Switch"},
		},
		"NAS-Port": Attribute{
			Type:  "integer",
			Value: []any{557},
		},
		"NAS-Port-Id": Attribute{
			Type:  "string",
			Value: []any{"ge-0/0/0.0"},
		},
		"NAS-Port-Type": Attribute{
			Type:  "integer",
			Value: []any{"Ethernet"},
		},
		"Service-Type": Attribute{
			Type:  "integer",
			Value: []any{"Call-Check"},
		},
		"User-Name": Attribute{
			Type:  "string",
			Value: []any{"662244e7ac84"},
		},
		"User-Password": Attribute{
			Type:  "string",
			Value: []any{"662244e7ac84"},
		},
	}

	mainSet := &RuleSet{
		Name: "Main",
		Rules: []*Rule{
			{
				Condition: &ConditionSet{
					Conditions: []*SimpleCondition{
						{
							Op: "eq",
							Lh: "device.registered",
							Rh: "false",
						},
					},
				},
				Policies: []string{"unregisteredDevice"},
				Accept:   true,
			},
			{
				Condition: &ConditionSet{
					Conditions: []*SimpleCondition{
						{
							Op: "contains",
							Lh: "device.tags",
							Rh: "\"802iface\"",
						},
					},
				},
				Policies: []string{"deviceTagIface"},
				Accept:   true,
			},
			{
				Condition: &ConditionSet{
					Conditions: []*SimpleCondition{
						{
							Op: "contains",
							Lh: "user.tags",
							Rh: "\"802iface\"",
						},
					},
				},
				Policies: []string{"userTagIface"},
				Accept:   true,
			},
			{
				Condition: &ConditionSet{
					Conditions: []*SimpleCondition{
						{
							Op: "contains",
							Lh: "user.groups",
							Rh: "\"FIM_Employee\"",
						},
					},
				},
				Policies: []string{"employee"},
				Accept:   true,
			},
			{
				Condition: nil,
				Policies:  []string{"student"},
				Accept:    true,
			},
		},
	}

	unregisteredDevice := &Policy{
		Name: "Unregistered Device",
		Actions: []*Action{
			{
				Op:  "set",
				Arg: "Tunnel-Type",
				Val: "VLAN",
			},
			{
				Op:  "set",
				Arg: "Tunnel-Medium-Type",
				Val: "IEEE-802",
			},
			{
				Op:  "set",
				Arg: "Airespace-Interface-Name",
				Val: "\"unregistered\"",
			},
		},
	}

	deviceTagIface := &Policy{
		Name: "Device with 802iface tag",
		Actions: []*Action{
			{
				Op:  "set",
				Arg: "Tunnel-Type",
				Val: "VLAN",
			},
			{
				Op:  "set",
				Arg: "Tunnel-Medium-Type",
				Val: "IEEE-802",
			},
			{
				Op:  "set",
				Arg: "Airespace-Interface-Name",
				Val: "device.tags.802iface",
			},
		},
	}

	userTagIface := &Policy{
		Name: "User with 802iface tag",
		Actions: []*Action{
			{
				Op:  "set",
				Arg: "Tunnel-Type",
				Val: "VLAN",
			},
			{
				Op:  "set",
				Arg: "Tunnel-Medium-Type",
				Val: "IEEE-802",
			},
			{
				Op:  "set",
				Arg: "Airespace-Interface-Name",
				Val: "user.tags.802iface",
			},
		},
	}

	employees := &Policy{
		Name: "Employee devices",
		Actions: []*Action{
			{
				Op:  "set",
				Arg: "Tunnel-Type",
				Val: "VLAN",
			},
			{
				Op:  "set",
				Arg: "Tunnel-Medium-Type",
				Val: "IEEE-802",
			},
			{
				Op:  "set",
				Arg: "Airespace-Interface-Name",
				Val: "\"employee\"",
			},
		},
	}

	students := &Policy{
		Name: "Student devices",
		Actions: []*Action{
			{
				Op:  "set",
				Arg: "Tunnel-Type",
				Val: "VLAN",
			},
			{
				Op:  "set",
				Arg: "Tunnel-Medium-Type",
				Val: "IEEE-802",
			},
			{
				Op:  "set",
				Arg: "Airespace-Interface-Name",
				Val: "\"student\"",
			},
		},
	}

	engine := &PolicyEngine{
		Ruleset: mainSet,
		Policies: PolicySet{
			"unregisteredDevice": unregisteredDevice,
			"deviceTagIface":     deviceTagIface,
			"userTagIface":       userTagIface,
			"employee":           employees,
			"student":            students,
		},
	}

	resp, accept, err := engine.Evaluate(&dev, &user, &attrs)
	if err != nil {
		t.Error(err)
	}

	if !accept {
		t.Error("did not accept")
	}

	t.Logf("%#v\n", resp)

	em, _ := json.Marshal(engine.Policies)
	t.Log(string(em))
}
