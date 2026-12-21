package events

import "time"

// События постов Telegram-канала. Публикует admin-service, читает бот.
//
// Каждое событие несёт полный снимок поста: боту не нужно ходить за ним
// обратно. Version растёт с каждой правкой — по нему бот отбрасывает
// снимок, который старше уже применённого.
//
// Расписание бота не касается: запланированный пост приходит как
// post.updated со status=scheduled, а post.published admin-service
// присылает сам, когда подойдёт время.
const (
	PostCreated   = "post.created"
	PostUpdated   = "post.updated"
	PostPublished = "post.published"
	// PostDeleted — удалён черновик или запланированный пост. Опубликованный
	// удалить нельзя: он уже в канале.
	PostDeleted = "post.deleted"
)

// PostParseMode — разметка Text: бот передаёт её в parse_mode.
const PostParseMode = "HTML"

type PostEvent struct {
	Envelop
	Payload PostPayload `json:"payload"`
}

// PostActor — кто совершил действие.
type PostActor struct {
	ID   uint   `json:"id"`
	Name string `json:"name,omitempty"`
}

// PostPayload — состояние поста на момент события.
type PostPayload struct {
	PostID  uint   `json:"postId"`
	Version uint   `json:"version"`
	Status  string `json:"status"`
	// Title — заголовок. Он уже входит в Text первой строкой жирным.
	Title string `json:"title,omitempty"`
	// Text — готовое сообщение для канала: заголовок и текст в
	// Telegram-HTML (Markdown из панели admin-service переводит сам).
	Text      string `json:"text"`
	ParseMode string `json:"parseMode"`
	// Buttons — ряды кнопок-ссылок под постом. У альбома (layout=group
	// с двумя и более вложениями) их не бывает: Telegram не прикрепляет.
	Buttons [][]PostButtonPayload `json:"buttons,omitempty"`

	Attachments []PostAttachmentPayload `json:"attachments"`
	// Layout — как отправить альбом: group — media group, slider —
	// слайдшоу (rich-сообщение с <tg-slideshow>, листается в самом посте).
	Layout string `json:"layout"`

	Author      PostActor  `json:"author"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	ScheduledAt *time.Time `json:"scheduledAt,omitempty"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	PublishedBy *PostActor `json:"publishedBy,omitempty"`
}

// PostButtonPayload — кнопка-ссылка: http(s) или tg://.
type PostButtonPayload struct {
	Text string `json:"text"`
	URL  string `json:"url"`
}

// PostAttachmentPayload — вложение в порядке показа. Kind: photo | video.
// Source: upload — файл в нашем S3, url — внешняя ссылка.
type PostAttachmentPayload struct {
	ID       uint   `json:"id"`
	Position uint   `json:"position"`
	Kind     string `json:"kind"`
	Source   string `json:"source"`
	URL      string `json:"url"`
	MimeType string `json:"mimeType,omitempty"`
	FileName string `json:"fileName,omitempty"`
	Size     int64  `json:"size,omitempty"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
}

func NewPostEvent(eventType string, payload PostPayload) PostEvent {
	return PostEvent{
		Envelop: NewEnvelop(eventType),
		Payload: payload,
	}
}
