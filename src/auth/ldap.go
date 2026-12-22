// This source file is part of the Packet Guardian project.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package auth

import (
	"context"
	"net/http"
	"strings"

	ldapc "github.com/jtblin/go-ldap-client/v2"
	"github.com/lfkeitel/verbose/v4"
	"github.com/packet-guardian/packet-guardian/src/common"
	"github.com/packet-guardian/packet-guardian/src/stores"
	"gopkg.in/ldap.v2"
)

func init() {
	authFunctions["ldap"] = &ldapAuthenticator{}
}

type ldapAuthenticator struct {
	baseString string
}

func (l *ldapAuthenticator) genBaseString(domain string) string {
	if l.baseString != "" {
		return l.baseString
	}

	domainParts := strings.Split(domain, ".")
	baseString := ""
	for i, d := range domainParts {
		baseString += "dc=" + d
		if i < len(domainParts)-1 {
			baseString += ","
		}
	}
	l.baseString = baseString
	return baseString
}

func (l *ldapAuthenticator) checkLogin(username, password string, r *http.Request, users stores.UserStore) bool {
	e := common.GetEnvironmentFromContext(r)
	// TODO: Support full LDAP servers and not just AD
	// TODO: Support multiple LDAP servers, not just one
	client := &ldapc.Client{
		Base:               l.genBaseString(e.Config.Auth.LDAP.DomainName),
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

	ctx := context.Background()
	ok, _, err := client.Authenticate(ctx, username, password)
	if err != nil && !ldap.IsErrorWithCode(err, ldap.LDAPResultInvalidCredentials) {
		e.Log.WithFields(verbose.Fields{
			"error":    err,
			"username": username,
			"package":  "auth:ldap",
		}).Error("Error authenticating with LDAP server")
		return false
	}

	if !ok {
		return false
	}

	user, err := users.GetUserByUsername(username)
	if err != nil {
		e.Log.WithFields(verbose.Fields{
			"error":   err,
			"package": "auth:ldap",
		}).Error("Error getting user")
		return false
	}
	if user.IsExpired() {
		e.Log.WithFields(verbose.Fields{
			"username": user.Username,
			"package":  "auth:ldap",
		}).Info("User expired")
		return false
	}

	return true
}
