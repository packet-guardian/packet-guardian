//go:build ignore

package controllers

import (
	"encoding/json"
	"log"
	"net"
	"net/http"

	ldapc "github.com/jtblin/go-ldap-client/v2"
	"github.com/packet-guardian/packet-guardian/src/common"
	"github.com/packet-guardian/packet-guardian/src/models"
	"github.com/packet-guardian/packet-guardian/src/stores"
)

type NAC struct {
	e       *common.Environment
	users   stores.UserStore
	devices stores.DeviceStore
	baseString string
}

type RadiusRequest struct {
	Username             RadiusRequestData `json:"User-Name"`
	Userpassword         RadiusRequestData `json:"User-Password"`
	NASIdentifier        RadiusRequestData `json:"NAS-Identifier"`
	NASIPAddress         RadiusRequestData `json:"NAS-IP-Address"`
	ServiceType          RadiusRequestData `json:"Service-Type"`
	CalledStationID      RadiusRequestData `json:"Called-Station-Id"`
	CallingStationID     RadiusRequestData `json:"Calling-Station-Id"`
	NASPortType          RadiusRequestData `json:"NAS-Port-Type"`
	NASPortID            RadiusRequestData `json:"NAS-Port-ID"`
	EventTimestamp       RadiusRequestData `json:"Event-Timestamp"`
	ConnectInfo          RadiusRequestData `json:"Connect-Info"`
	MessageAuthenticator RadiusRequestData `json:"Message-Authenticator"`
	AcctSessionID        RadiusRequestData `json:"Acct-Session-Id"`
}

type RadiusRequestData struct {
	Type  string   `json:"type"`
	Value []string `json:"value"`
}

func (r *RadiusRequest) GetVal(a string) interface{} {
	switch a {
	case "User-Name":
		return r.Username.Value[0]
	case "User-Password":
		return r.Userpassword.Value[0]
	case "NAS-Identifier":
		return r.NASIdentifier.Value[0]
	case "NAS-IP-Address":
		return r.NASIPAddress.Value[0]
	case "Service-Type":
		return r.ServiceType.Value[0]
	case "Called-Station-Id":
		return r.CalledStationID.Value[0]
	case "Calling-Station-Id":
		return r.CallingStationID.Value[0]
	case "NAS-Port-Type":
		return r.NASPortType.Value[0]
	case "Event-Timestamp":
		return r.EventTimestamp.Value[0]
	case "Connect-Info":
		return r.ConnectInfo.Value[0]
	case "Message-Authenticator":
		return r.MessageAuthenticator.Value[0]
	}
	return ""
}

type RadiusRespAttribute struct {
	Operation string   `json:"op"`
	Value     []string `json:"value"`
}

type RadiusResponse map[string]*RadiusRespAttribute

func NewNACController(e *common.Environment, ds stores.DeviceStore, us stores.UserStore) *NAC {
	return &NAC{
		e:       e,
		devices: ds,
		users:   us,
		baseString: "",
	}
}

func (n *NAC) HandleRadiusReq(w http.ResponseWriter, r *http.Request) {
	radiusreq := RadiusRequest{}
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode((&radiusreq)); err != nil {
		log.Print(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	log.Printf("%#v\n", radiusreq)

	deviceMac, err := net.ParseMAC(radiusreq.CallingStationID.Value[0])
	if err != nil {
		log.Print(err.Error())
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	device, _ := n.devices.GetDeviceByMAC(deviceMac)
	if device == nil {
		device = &models.Device{}
	}

	radresp := n.processRequest(device, &radiusreq)

	if radresp == nil {
		log.Printf("Rejected device %s; NAS Address: %s\n", radiusreq.CallingStationID.Value[0], radiusreq.NASIPAddress.Value[0])
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	log.Printf("Accepted device %s\n", radiusreq.CallingStationID.Value[0])
	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode(radresp)
}

func (n *NAC) processRequest(device *models.Device, req *RadiusRequest) RadiusResponse {
	env := make(map[string]interface{})
	resp := RadiusResponse{}

	user, groups, err := n.getUserDetails(req.GetVal("User-Name").(string), req.GetVal("User-Pass").(string))
	if err != nil {
		n.e.Log.Errorln(err.Error())
		return nil
	}

	env["auth-groups"] = groups
	env["user"] = user
	env["authenticated"] = user.ID != 0
	env["device"] = device
	env["req"] = req
	env["resp"] = resp

	rules := getRuleSet()

	for _, rule := range rules {
		// If rule.conditions
		// then eval(rule.actions)
	}

	return resp
}

func (n *NAC) genBaseString(domain string) string {
	if n.baseString != "" {
		return n.baseString
	}

	domainParts := strings.Split(domain, ".")
	baseString := ""
	for i, d := range domainParts {
		baseString += "dc=" + d
		if i < len(domainParts)-1 {
			baseString += ","
		}
	}
	n.baseString = baseString
	return baseString
}

func (n *NAC) getUserDetails(username, password string) (*models.User, []string, error) {
	var groups []string

	if password != "" {
		client := &ldapc.Client{
			Base:               n.genBaseString(e.Config.Auth.LDAP.DomainName),
			Host:               e.Config.Auth.LDAP.Server,
			Port:               e.Config.Auth.LDAP.Port,
			BindDN:             e.Config.Auth.LDAP.BindDN,
			BindPassword:       e.Config.Auth.LDAP.BindPassword,
			UseSSL:             e.Config.Auth.LDAP.UseSSL,
			SkipTLS:            e.Config.Auth.LDAP.SkipTLS,
			InsecureSkipVerify: e.Config.Auth.LDAP.InsecureSkipVerify,
			ServerName:         e.Config.Auth.LDAP.Server,
			UserFilter:         "(sAMAccountName=%s)",
			GroupFilter:        "(member={dn})",
			Attributes:         []string{"sAMAccountName", "mail", "cn"},
		}
		defer client.Close()

		ok, _, err := client.Authenticate(username, password)
		if err != nil {
			return nil, nil, err
		}

		if !ok {
			return nil, nil, nil
		}

		groups, err = client.GetGroupsOfUser(username)
		if err != nil {
			return nil, nil, err
		}
	}

	user, _ := n.users.GetUserByUsername(username)
	return user, groups, nil
}

type condition struct {
	disjoint   bool // false = AND; true = OR; default = false
	obj        string // "auth-groups", "user", "authenticated", "device", "req", "resp"
	prop       string
	comparitor string // "=", "!=", ">", "<", "<=", ">=", "co", "be", "en"
	value      string
}

type action struct {
	action   string // modify or finish
	nextStep string // accept, reject, continue
	obj      string
	prop     string
	radop    string // "=", ":=", "+=" Defaults to ":="
	value    string
}

// Return (continue? accept?)
func (a action) eval(env map[string]interface{}) (bool, bool) {
	if a.action == "finish" {
		return a.nextStep == "continue", a.nextStep == "accept"
	}

	switch a.obj {
	case "resp":
		resp := env["resp"].(RadiusResponse)

		if a.radop == "" {
			a.radop = ":="
		}

		resp[a.prop] = &RadiusRespAttribute{
			Operation: a.radop,
			Value:     []string{a.value},
		}

	case "prop":
		env[a.prop] = a.value
	}

	return true, false
}

type rule struct {
	conditions []condition
	actions   []action
}

func (r *rule) matches(env map[string]interface{}) bool {
	for _, cond := range c.conditions {

	}
	return true
}

func getRuleSet() []rule {
	return []*rule{
		&{
			conditions: []condition{
				{
					obj:        "req",
					prop:       "NAS-Identifier",
					comparitor: "co",
					value:      "Boon",
				}
			},

			actions: []action{
				{
					action: "modify",
					obj:    "resp",
					prop:   "Tunnel-Type",
					value:  "VLAN",
				},
				{
					action: "modify",
					obj:    "resp",
					prop:   "Tunnel-Medium-Type",
					value:  "IEEE-802",
				},
				{
					action: "modify",
					obj:    "resp",
					prop:   "Tunnel-Private-Group-Id",
					value:  "645",
				},
				{
					action:   "finish",
					nextStep: "accept",
				},
			},
		},
	}
}
