module gateway

go 1.25.0

require (
	github.com/google/uuid v1.6.0
	lab5/auth v0.0.0
)

require github.com/golang-jwt/jwt/v5 v5.3.1 // indirect

replace lab5/auth => ../auth
