package database

// registeredModels holds all database models that should be migrated.
// It supports core models and extension models (e.g. from sprinklr-im-core).
var registeredModels []interface{}

// RegisterModels allows other packages to add models for migration.
func RegisterModels(models ...interface{}) {
	registeredModels = append(registeredModels, models...)
}
