package auth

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
	userIdHeader          = "X-User-ID"
	userNameHeader        = "X-User-Name"
	userBanHeader         = "X-User-Ban"
	userBanReasonHeader   = "X-User-Ban-Reason"
	userBanDetailHeader   = "X-User-Ban-Detail"
	userBanTimeHeader     = "X-User-Ban-Time"
	userPermissionsHeader = "X-User-Permissions"
	userRolesHeader       = "X-User-Roles"
)

// RBAC CONSTS
const (
	wildcard       = "*"
	scopeSeparator = "@"
)
