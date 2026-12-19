package s3

// StorageConfig - конфигурация хранилища
type StorageConfig struct {
	Endpoint        string `yaml:"endpoint" env:"STORAGE_ENDPOINT"`
	Bucket          string `yaml:"bucket" env:"STORAGE_BUCKET"`
	AccessKeyID     string `yaml:"access_key_id" env:"STORAGE_ACCESS_KEY_ID"`
	SecretAccessKey string `yaml:"secret_access_key" env:"STORAGE_SECRET_ACCESS_KEY"`
	Region          string `yaml:"region" env:"STORAGE_REGION"`
	UseSSL          bool   `yaml:"use_ssl" env:"STORAGE_USE_SSL"`
	// BaseURL — публичный префикс раздачи. Обязан быть одинаковым во всех
	// сервисах, иначе один объект получит разные URL.
	BaseURL string `yaml:"base_url" env:"STORAGE_BASE_URL"`
}
