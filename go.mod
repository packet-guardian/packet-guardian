module github.com/packet-guardian/packet-guardian

replace github.com/gorilla/sessions v1.4.0 => github.com/packet-guardian/sessions v1.4.1

require (
	bitbucket.org/ckvist/twilio v0.0.0-20170512072134-13c593a1721b
	github.com/BurntSushi/toml v1.5.0
	github.com/DATA-DOG/go-sqlmock v1.5.2
	github.com/dchest/captcha v0.0.0-20170622155422-6a29415a8364
	github.com/elazarl/go-bindata-assetfs v1.0.1
	github.com/go-sql-driver/mysql v1.9.3
	github.com/gofrs/uuid v3.2.0+incompatible
	github.com/gorilla/context v1.1.2
	github.com/gorilla/securecookie v1.1.2
	github.com/gorilla/sessions v1.4.0
	github.com/jtblin/go-ldap-client/v2 v2.1.1
	github.com/julienschmidt/httprouter v1.3.0
	github.com/lfkeitel/verbose/v4 v4.0.1
	github.com/oec/goradius v0.0.0-20151001122308-dce7f6ef2e5a
	github.com/packet-guardian/cas-auth v1.0.3
	github.com/packet-guardian/dhcp-lib v1.4.0
	github.com/packet-guardian/useragent v0.0.0-20181215171402-b01a15b7aeb8
	golang.org/x/crypto v0.48.0
	golang.org/x/text v0.34.0
	gopkg.in/ldap.v2 v2.5.1
	gopkg.in/mail.v2 v2.3.1
	gopkg.in/tylerb/graceful.v1 v1.2.15
)

require (
	filippo.io/edwards25519 v1.1.0 // indirect
	github.com/Azure/go-ntlmssp v0.1.1 // indirect
	github.com/go-asn1-ber/asn1-ber v1.5.8-0.20250403174932-29230038a667 // indirect
	github.com/go-ldap/ldap/v3 v3.4.13 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/packet-guardian/pg-dhcp v2.0.0+incompatible // indirect
	golang.org/x/net v0.50.0 // indirect
	gopkg.in/alexcesaro/quotedprintable.v3 v3.0.0-20150716171945-2caba252f4dc // indirect
	gopkg.in/asn1-ber.v1 v1.0.0-20170511165959-379148ca0225 // indirect
	gopkg.in/yaml.v2 v2.4.0 // indirect
)

go 1.26.5
