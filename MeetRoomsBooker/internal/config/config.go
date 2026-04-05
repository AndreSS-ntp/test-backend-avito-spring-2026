package config

import "os"

const (
	Addr            = "0.0.0.0:8080"
	DummyAdminUUID  = "11111111-1111-1111-1111-111111111111"
	DummyUserUUID   = "22222222-2222-2222-2222-222222222222"
	DummyAdminEmail = "admin@avito.ru"
	DummyUserEmail  = "user@avito.ru"
)

var DBURL = os.Getenv("DB_URL")
var JWTSecret = os.Getenv("JWT_SECRET")
