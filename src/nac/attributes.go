package nac

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/packet-guardian/packet-guardian/src/models"
)

func lookupAttribute(name string, device *models.Device, user *models.User, req RadiusReq) ([]string, error) {
	if len(name) >= 2 {
		if name[0] == '"' && name[len(name)-1] == '"' {
			return []string{strings.ReplaceAll(strings.Trim(name, `"`), `\"`, `"`)}, nil
		}
	}

	parts := strings.Split(name, ".")

	switch parts[0] {
	case "device":
		return lookupDeviceAttribute(device, parts[1:]), nil
	case "user":
		return lookupUserAttribute(user, parts[1:]), nil
	case "request":
		return lookupRequestAttribute(req, parts[1]), nil
	}

	return []string{""}, fmt.Errorf("invalid object lookup: %s", name)
}

func lookupDeviceAttribute(device *models.Device, attrs []string) []string {
	if len(attrs) == 1 {
		attr := strings.ToLower(attrs[0])

		switch attr {
		case "registered":
			return []string{boolToString(device.ID != 0)}
		case "id":
			return []string{strconv.Itoa(device.ID)}
		case "mac":
			return []string{device.MAC.String()}
		case "username":
			return []string{device.Username}
		case "blocked":
			return []string{boolToString(device.IsBlacklisted())}
		case "flagged":
			return []string{boolToString(device.Flagged)}
		case "tags":
			return slices.Collect(maps.Keys(device.Tags))
		}
	}

	if len(attrs) == 2 && strings.ToLower(attrs[0]) == "tags" {
		return []string{device.Tags[strings.ToLower(attrs[1])]}
	}

	return []string{""}
}

func lookupUserAttribute(user *models.User, attrs []string) []string {
	if len(attrs) == 1 {
		attr := strings.ToLower(attrs[0])

		switch attr {
		case "local":
			return []string{boolToString(user.ID != 0)}
		case "id":
			return []string{strconv.Itoa(user.ID)}
		case "username":
			return []string{user.Username}
		case "blocked":
			return []string{boolToString(user.IsBlacklisted())}
		case "tags":
			return slices.Collect(maps.Keys(user.Tags))
		}
	}

	if len(attrs) == 2 && strings.ToLower(attrs[0]) == "tags" {
		return []string{user.Tags[strings.ToLower(attrs[1])]}
	}
	return []string{""}
}

func lookupRequestAttribute(req RadiusReq, attr string) []string {
	switch attr {
	case "wired":
		r := req.GetString("NAS-Port-Type")
		return []string{boolToString(r == "Ethernet")}
	case "wireless":
		r := req.GetString("NAS-Port-Type")
		return []string{boolToString(r == "Wireless-802.11")}
	case "mab":
		r := req.GetString("Calling-Station-Id")
		r = strings.ReplaceAll(r, "-", "")
		r = strings.ToLower(r)

		username := req.GetString("User-Name")
		password := req.GetString("User-Password")
		return []string{boolToString(username == password && r == username)}
	}

	ret := req.GetString(attr)
	return []string{ret}
}
