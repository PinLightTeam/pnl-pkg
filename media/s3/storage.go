package s3

import (
	"context"

	"github.com/PinLightTeam/pnl-pkg/types"
)

// Storage — content-addressed хранилище файлов.
//
// Ключ объекта выводится из SHA256 ИСХОДНЫХ байтов, поэтому один и тот же файл,
// загруженный дважды (в том числе из разных сервисов), занимает место один раз
// и получает один и тот же ключ. Прямое следствие: объект разделяется между
// сущностями, и удаления в интерфейсе нет — см. решения 7 и 8 в
// .scratch/storage-rewrite/spec.md.
type Storage interface {
	// Upload загружает файл. data — полные байты; при лимите в 5 МБ стриминг
	// не нужен, а content-addressed ключ требует хеша до записи.
	Upload(ctx context.Context, data []byte, opts UploadOptions) (*types.Photo, error)

	// UploadMultiple загружает несколько файлов. Fail-fast: при первой ошибке
	// остальные отменяются и возвращается error, частичный результат не
	// отдаётся.
	UploadMultiple(ctx context.Context, files []FileUpload) (types.Photos, error)

	// GetURL возвращает публичный URL объекта.
	GetURL(storageKey string) string

	// Exists проверяет существование объекта.
	Exists(ctx context.Context, storageKey string) (bool, error)
}

// String строковое представление
func (c CategoryStorage) String() string {
	return string(c)
}

// Validate проверяет валидность категории, если вашей нет, добавить выше
func (c CategoryStorage) Validate() error {
	switch c {
	case CategoryMarkPhoto, CategoryCommentPhoto, CategoryTemp, CategoryCategories, CategoryProfileAvatar, CategoryAchievement, CategoryPost:
		return nil
	default:
		return ErrInvalidCategory
	}
}
