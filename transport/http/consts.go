package http

// CONTEXT KEY CONSTS
const (
	UserIDKey          string = "userID"
	UsernameKey        string = "userName"
	UserIsAdminKey     string = "isAdmin"
	UserIsBannedKey    string = "isBanned"
	UserPermissionsKey string = "userPermissions"
	UserRolesKey       string = "userRoles"
)

// HEADERS CONSTS
const (
	UserIdHeader          = "X-User-ID"
	UserNameHeader        = "X-User-Name"
	UserBanHeader         = "X-User-Ban"
	UserBanReasonHeader   = "X-User-Ban-Reason"
	UserBanDetailHeader   = "X-User-Ban-Detail"
	UserBanTimeHeader     = "X-User-Ban-Time"
	UserPermissionsHeader = "X-User-Permissions"
	UserRolesHeader       = "X-User-Roles"
)

// RBAC CONSTS
const (
	Wildcard       = "*"
	ScopeSeparator = "@"
)
