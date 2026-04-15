package configs

import (
	"os"
	"github.com/joho/godotenv"
)
 


type Config struct {
	AppPort string
	DBUrl string
	RedisAddr string
	RabbitURL string
	JWTSecret string
}


func Load() Config {

	godotenv.Load()

	return Config{
		AppPort: os.Getenv("APP_PORT"),
		DBUrl: os.Getenv("DB_URL"),
		RedisAddr: os.Getenv("REDIS_ADDR"),
		RabbitURL: os.Getenv("RABBIT_URL"),
		JWTSecret: os.Getenv("JWT_SECRET"),
	}
}



