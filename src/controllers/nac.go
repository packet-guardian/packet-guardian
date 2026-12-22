package controllers

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/lfkeitel/verbose/v4"
	"github.com/packet-guardian/packet-guardian/src/common"
	"github.com/packet-guardian/packet-guardian/src/nac"
	"github.com/packet-guardian/packet-guardian/src/stores"
)

type NAC struct {
	e              *common.Environment
	enabled        bool
	stores         stores.StoreCollection
	baseString     string
	preAuthEngine  *nac.PolicyEngine
	authEngine     *nac.PolicyEngine
	postAuthEngine *nac.PolicyEngine
}

func NewNACController(e *common.Environment, stores stores.StoreCollection) *NAC {
	n := &NAC{
		e:          e,
		stores:     stores,
		baseString: "",
	}
	n.loadSettings()
	return n
}

func (n *NAC) loadSettings() {
	// Load if NAC is enabled
	enabled, _ := n.e.DB.GetSettingOrDefault(common.NACEnabled, "false")
	n.enabled = common.StringToBool(enabled)

	// Load all polices. The policy list is common to all endpoint engins.
	policies, err := n.stores.Policies.GetAllPolicies()
	if err != nil {
		n.e.Log.WithField("error", err.Error()).Error("Failed to load NAC policies")
	}

	// Load the Pre Auth stage engine
	rsSettingName, _ := n.e.DB.GetSettingOrDefault(common.NACPreAuthRuleSet, "Pre Auth")
	rs, err := n.stores.RuleSets.Get(rsSettingName)
	if err != nil {
		n.e.Log.WithFields(verbose.Fields{
			"ruleset": rsSettingName,
			"error":   err.Error(),
		}).Error("Failed to load pre auth ruleset")
	}

	n.preAuthEngine = &nac.PolicyEngine{
		Ruleset:  rs,
		Policies: nac.PolicySliceToSet(policies),
	}

	// Load the Auth stage engine
	rsSettingName, _ = n.e.DB.GetSettingOrDefault(common.NACAuthRuleSet, "Auth")
	rs, err = n.stores.RuleSets.Get(rsSettingName)
	if err != nil {
		n.e.Log.WithFields(verbose.Fields{
			"ruleset": rsSettingName,
			"error":   err.Error(),
		}).Error("Failed to load auth ruleset")
	}

	n.authEngine = &nac.PolicyEngine{
		Ruleset:  rs,
		Policies: nac.PolicySliceToSet(policies),
	}

	// Load the Post Auth stage engine
	rsSettingName, _ = n.e.DB.GetSettingOrDefault(common.NACPostAuthRuleSet, "Post Auth")
	rs, err = n.stores.RuleSets.Get(rsSettingName)
	if err != nil {
		n.e.Log.WithFields(verbose.Fields{
			"ruleset": rsSettingName,
			"error":   err.Error(),
		}).Error("Failed to load post auth ruleset")
	}

	n.postAuthEngine = &nac.PolicyEngine{
		Ruleset:  rs,
		Policies: nac.PolicySliceToSet(policies),
	}
}

func (n *NAC) ProcessPreAuth(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if !n.enabled {
		return
	}

	radiusreq := make(nac.RadiusReq)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode((&radiusreq)); err != nil {
		log.Print(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	deviceMac, err := net.ParseMAC(radiusreq.GetString(nac.AttrCallingStationID))
	if err != nil {
		log.Print(err.Error())
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	device, err := n.stores.Devices.GetDeviceByMAC(deviceMac)
	if err != nil {
		n.e.Log.WithField("error", err.Error()).Error("Failed to retrieve device")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	user, err := n.stores.Users.GetUserByUsername(radiusreq.GetString(nac.AttrUserName))
	if err != nil {
		n.e.Log.WithField("error", err.Error()).Error("Failed to retrieve user")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	resp, accept, err := n.preAuthEngine.Evaluate(device, user, radiusreq)
	if !accept {
		n.e.Log.WithFields(verbose.Fields{
			"package":  "controllers:nac",
			"username": radiusreq.GetString(nac.AttrUserName),
			"device":   radiusreq.GetString(nac.AttrCallingStationID),
			"nas":      radiusreq.GetString(nac.AttrNASIPAddress),
		}).Info("Rejected device")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	n.e.Log.WithFields(verbose.Fields{
		"package":  "controllers:nac",
		"username": radiusreq.GetString(nac.AttrUserName),
		"device":   radiusreq.GetString(nac.AttrCallingStationID),
		"nas":      radiusreq.GetString(nac.AttrNASIPAddress),
	}).Info("Accepted device")

	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (n *NAC) ProcessAuth(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if !n.enabled {
		return
	}

	radiusreq := make(nac.RadiusReq)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode((&radiusreq)); err != nil {
		log.Print(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	macAddr := radiusreq.GetString(nac.AttrCallingStationID)
	username := radiusreq.GetString(nac.AttrUserName)
	password := radiusreq.GetString(nac.AttrUserPassword)

	smooshedMac := strings.ToLower(strings.ReplaceAll(macAddr, "-", ""))
	isMab := username == password && smooshedMac == username

	if !isMab { // Hardcoded as this is the only allowed auth flow
		w.WriteHeader(http.StatusNoContent)
		return
	}

	deviceMac, err := net.ParseMAC(macAddr)
	if err != nil {
		log.Print(err.Error())
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	device, err := n.stores.Devices.GetDeviceByMAC(deviceMac)
	if err != nil {
		n.e.Log.WithField("error", err.Error()).Error("Failed to retrieve device")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	user, err := n.stores.Users.GetUserByUsername(device.Username)
	if err != nil {
		n.e.Log.WithField("error", err.Error()).Error("Failed to retrieve user")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	resp, accept, err := n.authEngine.Evaluate(device, user, radiusreq)
	if !accept {
		n.e.Log.WithFields(verbose.Fields{
			"package":  "controllers:nac",
			"username": radiusreq.GetString(nac.AttrUserName),
			"device":   radiusreq.GetString(nac.AttrCallingStationID),
			"nas":      radiusreq.GetString(nac.AttrNASIPAddress),
		}).Info("Rejected device")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	n.e.Log.WithFields(verbose.Fields{
		"package":  "controllers:nac",
		"username": radiusreq.GetString(nac.AttrUserName),
		"device":   radiusreq.GetString(nac.AttrCallingStationID),
		"nas":      radiusreq.GetString(nac.AttrNASIPAddress),
	}).Info("Accepted device")

	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (n *NAC) ProcessPostAuth(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if !n.enabled {
		return
	}

	radiusreq := make(nac.RadiusReq)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode((&radiusreq)); err != nil {
		log.Print(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	macAddr := radiusreq.GetString(nac.AttrCallingStationID)
	username := radiusreq.GetString(nac.AttrUserName)
	password := radiusreq.GetString(nac.AttrUserPassword)

	// isMab
	smooshedMac := strings.ToLower(strings.ReplaceAll(macAddr, "-", ""))
	isMab := username == password && smooshedMac == username
	// End isMab

	deviceMac, err := net.ParseMAC(macAddr)
	if err != nil {
		log.Print(err.Error())
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	device, err := n.stores.Devices.GetDeviceByMAC(deviceMac)
	if err != nil {
		n.e.Log.WithField("error", err.Error()).Error("Failed to retrieve device")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	lookupUsername := username
	if isMab {
		lookupUsername = device.Username
	}

	user, err := n.stores.Users.GetUserByUsername(lookupUsername)
	if err != nil {
		n.e.Log.WithField("error", err.Error()).Error("Failed to retrieve user")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if !isMab && !device.IsRegistered() {
		// Fill in device information
		device.Username = user.Username
		device.Description = "Auto registration from RADIUS"
		device.RegisteredFrom = net.ParseIP(radiusreq.GetString(nac.AttrNASIPAddress))
		device.Expires = user.DeviceExpiration.NextExpiration(n.e, time.Now())
		device.DateRegistered = time.Now()
		device.LastSeen = time.Now()
		device.UserAgent = "RADIUS"

		// Save new device
		if err := device.Save(); err != nil {
			n.e.Log.WithFields(verbose.Fields{
				"error":   err,
				"package": "controllers:api:device",
			}).Error("Error saving device")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		n.e.Log.WithFields(verbose.Fields{
			"package":    "controllers:api:device",
			"mac":        device.MAC.String(),
			"changed-by": radiusreq.GetString(nac.AttrNASIdentifier),
			"username":   user.Username,
			"action":     "register_device",
			"manual":     false,
		}).Info("Device registered via RADIUS")
	}

	resp, accept, err := n.authEngine.Evaluate(device, user, radiusreq)
	if !accept {
		n.e.Log.WithFields(verbose.Fields{
			"package":  "controllers:nac",
			"username": radiusreq.GetString(nac.AttrUserName),
			"device":   radiusreq.GetString(nac.AttrCallingStationID),
			"nas":      radiusreq.GetString(nac.AttrNASIPAddress),
		}).Info("Rejected device")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	n.e.Log.WithFields(verbose.Fields{
		"package":  "controllers:nac",
		"username": radiusreq.GetString(nac.AttrUserName),
		"device":   radiusreq.GetString(nac.AttrCallingStationID),
		"nas":      radiusreq.GetString(nac.AttrNASIPAddress),
	}).Info("Accepted device")

	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (n *NAC) ProcessAcct(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if !n.enabled {
		return
	}

	radiusreq := make(nac.RadiusReq)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode((&radiusreq)); err != nil {
		log.Print(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	n.e.Log.Debugf("%#v", radiusreq)
	w.WriteHeader(http.StatusNoContent)
}

func (n *NAC) Dashboard(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	data := map[string]interface{}{
		"nacEnabled":         n.enabled,
		"currentConnections": "9000+",
	}

	n.e.Views.NewView("admin-nac-dashboard", r).Render(w, data)
}

func (n *NAC) PolicyPage(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	data := map[string]interface{}{
		"nacEnabled":         n.enabled,
		"currentConnections": "9000+",
	}

	n.e.Views.NewView("admin-nac-dashboard", r).Render(w, data)
}
