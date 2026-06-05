package storage

import "os"

type Config struct {
	BucketName string
	Endpoint   string
	Region     string
	AccessKey  string
	SecretKey  string
}

func LoadConfigFromEnv() *Config {
	region := os.Getenv("STORAGE_REGION")
	if region == "" {
		region = "us-east-1"
	}
	return &Config{
		BucketName: os.Getenv("STORAGE_BUCKET_NAME"),
		Endpoint:   os.Getenv("STORAGE_ENDPOINT"),
		Region:     region,
		AccessKey:  os.Getenv("STORAGE_ACCESS_KEY"),
		SecretKey:  os.Getenv("STORAGE_SECRET_KEY"),
	}
}
