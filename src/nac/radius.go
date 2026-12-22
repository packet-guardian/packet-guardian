package nac

import "strconv"

const (
	AttrAcctAuthentic                  = "Acct-Authentic"
	AttrAcctDelayTime                  = "Acct-Delay-Time"
	AttrAcctInputGigawords             = "Acct-Input-Gigawords"
	AttrAcctInputOctets                = "Acct-Input-Octets"
	AttrAcctInputPackets               = "Acct-Input-Packets"
	AttrAcctOutputGigawords            = "Acct-Output-Gigawords"
	AttrAcctOutputOctets               = "Acct-Output-Octets"
	AttrAcctOutputPackets              = "Acct-Output-Packets"
	AttrAcctSessionID                  = "Acct-Session-Id"
	AttrAcctSessionTime                = "Acct-Session-Time"
	AttrAcctStatusType                 = "Acct-Status-Type"
	AttrAcctTerminateCause             = "Acct-Terminate-Cause"
	AttrAcctUniqueSessionID            = "Acct-Unique-Session-Id"
	AttrAirespaceInterfaceName         = "Airespace-Interface-Name"
	AttrCalledStationID                = "Called-Station-Id"
	AttrCallingStationID               = "Calling-Station-Id"
	AttrConnectInfo                    = "Connect-Info"
	AttrEAPKeyName                     = "EAP-Key-Name"
	AttrEventTimestamp                 = "Event-Timestamp"
	AttrFramedIPAddress                = "Framed-IP-Address"
	AttrFramedMTU                      = "Framed-MTU"
	AttrFreeRADIUSAcctSessionStartTime = "FreeRADIUS-Acct-Session-Start-Time"
	AttrMessageAuthenticator           = "Message-Authenticator"
	AttrNASIdentifier                  = "NAS-Identifier"
	AttrNASIPAddress                   = "NAS-IP-Address"
	AttrNASPort                        = "NAS-Port"
	AttrNASPortID                      = "NAS-Port-Id"
	AttrNASPortType                    = "NAS-Port-Type"
	AttrServiceType                    = "Service-Type"
	AttrSessionTimeout                 = "Session-Timeout"
	AttrTmpString9                     = "Tmp-String-9"
	AttrTunnelMediumType               = "Tunnel-Medium-Type"
	AttrTunnelPrivateGroupID           = "Tunnel-Private-Group-Id"
	AttrTunnelType                     = "Tunnel-Type"
	AttrUserName                       = "User-Name"
	AttrUserPassword                   = "User-Password"
	AttrWLANAKMSuite                   = "WLAN-AKM-Suite"
	AttrWLANGroupCipher                = "WLAN-Group-Cipher"
	AttrWLANPairwiseCipher             = "WLAN-Pairwise-Cipher"
)

const (
	TunnelTypeVlan = "VLAN"
)

const (
	TunnelMediumType802 = "IEEE-802"
)

type RadiusReq map[string]Attribute

type Attribute struct {
	Type  string `json:"type"`
	Value []any  `json:"value"`
}

func (attrs RadiusReq) GetString(name string) string {
	s, _ := attrs.GetSingleString(name)
	return s
}

func (attrs RadiusReq) GetSingleString(name string) (string, bool) {
	attr, exists := attrs[name]
	if !exists {
		return "", false
	}

	if len(attr.Value) == 0 {
		return "", true
	}

	switch v := attr.Value[0].(type) {
	case string:
		return v, true
	case int:
		return strconv.Itoa(v), true
	default:
		return "", true
	}
}

func (attrs RadiusReq) GetInt(name string) int {
	s, _ := attrs.GetSingleInt(name)
	return s
}

func (attrs RadiusReq) GetSingleInt(name string) (int, bool) {
	attr, exists := attrs[name]
	if !exists {
		return 0, false
	}

	if attr.Type != "integer" || len(attr.Value) == 0 {
		return 0, true
	}

	return attr.Value[0].(int), true
}

type RadiusAttributeT interface {
	string | int
}

type RespAttributes map[string]RespAttribute

type RespAttribute struct {
	Operation string `json:"op"`
	Value     []any  `json:"value"`
}

func NewRespAttributes() RespAttributes {
	return make(RespAttributes)
}

func (ra RespAttributes) Set(name string, value any) {
	ra[name] = RespAttribute{
		Operation: ":=",
		Value:     []any{value},
	}
}

func (ra RespAttributes) SetMulti(name string, value []any) {
	ra[name] = RespAttribute{
		Operation: "+=",
		Value:     value,
	}
}

func (ra RespAttributes) Delete(name string) {
	delete(ra, name)
}
