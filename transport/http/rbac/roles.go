package rbac

// Слаги системных ролей auth-бэкенда (modules/rbac/catalog.py).
// Иерархия: user < moderator < admin < owner.
const (
	RoleModerator = "moderator"
	RoleAdmin     = "admin"
	RoleOwner     = "owner"
)

// moderatorOrHigher — роли с рангом не ниже модератора. Роли в
// X-User-Roles перечислены только назначенные напрямую, без родителей:
// у администратора слага moderator в списке нет, поэтому старшие роли
// называются явно.
var moderatorOrHigher = map[string]struct{}{
	RoleModerator: {},
	RoleAdmin:     {},
	RoleOwner:     {},
}

// IsModeratorOrHigher — есть ли среди ролей модератор или старше.
// Scoped-роль (`moderator@chat:1`) не считается: она даёт права только
// внутри своего объекта, а не на модерацию в целом. Суперпользователь
// проходит всегда.
func IsModeratorOrHigher(roles []string, isSuperuser bool) bool {
	if isSuperuser {
		return true
	}
	for _, role := range roles {
		if _, ok := moderatorOrHigher[role]; ok {
			return true
		}
	}
	return false
}
