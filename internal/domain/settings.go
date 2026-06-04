package domain

// Setting is a single key/value application parameter, editable by an admin and seedable from the
// environment. Stored as text; typed accessors live in the settings service.
type Setting struct {
	Key   string `gorm:"column:key;primaryKey"`
	Value string `gorm:"column:value;not null"`
}

func (Setting) TableName() string { return "setting" }

// Known setting keys.
const (
	SettingAssociationEnabled = "association_enabled"

	SettingADURL           = "ad_url"            // ldap(s)://host:port
	SettingADBindDN        = "ad_bind_dn"        // service account DN
	SettingADBindPassword  = "ad_bind_password"  // service account password (write-only in the API)
	SettingADBaseDN        = "ad_base_dn"        // search base
	SettingADFilter        = "ad_filter"         // search filter, e.g. (objectClass=user)
	SettingADAttribute     = "ad_attribute"      // attribute used as the identifier value
	SettingADFirstNameAttr = "ad_firstname_attr" // attribute mapped to the associated first name
	SettingADLastNameAttr  = "ad_lastname_attr"  // attribute mapped to the associated last name

	// LDAP login: authenticate humans against a directory and derive their role from group
	// membership. No sync — the local account is created on first successful login.
	SettingLDAPLoginEnabled  = "ldap_login_enabled"
	SettingLDAPURL           = "ldap_url"            // ldap(s)://host:port
	SettingLDAPStartTLS      = "ldap_starttls"       // upgrade a plain ldap:// connection via StartTLS
	SettingLDAPBindDN        = "ldap_bind_dn"        // service account used to find the user
	SettingLDAPBindPassword  = "ldap_bind_password"  // service account password (write-only in the API)
	SettingLDAPBaseDN        = "ldap_base_dn"        // user search base
	SettingLDAPUserAttr      = "ldap_user_attr"      // login attribute, e.g. sAMAccountName / uid / mail
	SettingLDAPAdminGroup    = "ldap_admin_group"    // group (DN or CN) granting the admin role
	SettingLDAPOperatorGroup = "ldap_operator_group" // group (DN or CN) granting the operator role
	SettingLDAPReaderGroup   = "ldap_reader_group"   // group (DN or CN) granting the reader role
)
