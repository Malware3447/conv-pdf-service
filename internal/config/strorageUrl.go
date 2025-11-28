package config

type StorageURL struct {
	TemplateStorage  string `yaml:template_storage" env-required:"true"`
	TemporaryStorage string `yaml:temporary_storage" env-required:"true"`
}
