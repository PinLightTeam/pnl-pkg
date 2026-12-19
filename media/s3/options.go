package s3

type UploadOptions struct {
	FileName string          // Исходное имя файла, идёт в user-metadata
	Category CategoryStorage // Категория хранения, идёт в user-metadata
	MimeType string          // Если пусто — определяется по содержимому
	MaxSize  int64           // Максимальный размер (байты)
	// Optimize перекодирует изображение перед записью. Применяется только при
	// первой заливке: если объект с таким ключом уже есть, запись не
	// происходит вовсе.
	Optimize bool
	Metadata map[string]string // Дополнительные user-metadata
}

type FileUpload struct {
	Data    []byte
	Options UploadOptions
}
