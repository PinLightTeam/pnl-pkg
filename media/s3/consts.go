package s3

type CategoryStorage string

const (
	CategoryMarkPhoto    CategoryStorage = "marks"
	CategoryCommentPhoto CategoryStorage = "comments"
	// CategoryTemp нигде не используется. Учти: категория больше не входит в
	// ключ объекта (решение 12), поэтому повесить на неё lifecycle-политику по
	// префиксу нельзя.
	CategoryTemp          CategoryStorage = "temp"
	CategoryCategories    CategoryStorage = "categories"
	CategoryProfileAvatar CategoryStorage = "avatars"
	CategoryAchievement   CategoryStorage = "achievements"
	CategoryPost          CategoryStorage = "posts"
)
