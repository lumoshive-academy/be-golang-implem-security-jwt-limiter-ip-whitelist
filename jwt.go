package main

// import (
// 	"fmt"
// 	"time"

// 	"github.com/golang-jwt/jwt/v5"
// )

// // Secret key yang digunakan untuk menandatangani token (simpan di ENV di dunia nyata)
// var mySecretKey = []byte("rahasia-negara-sangat-aman")

// // CustomClaims mendefinisikan data apa saja yang ingin dimasukkan ke dalam token
// type MyCustomClaims struct {
// 	Username string `json:"username"`
// 	Role     string `json:"role"`
// 	jwt.RegisteredClaims
// }

// // 1. Fungsi untuk Membuat Token
// func GenerateJWT(username, role string) (string, error) {
// 	// Menentukan claims (isi data)
// 	claims := MyCustomClaims{
// 		username,
// 		role,
// 		jwt.RegisteredClaims{
// 			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)), // Expired dalam 2 jam
// 			IssuedAt:  jwt.NewNumericDate(time.Now()),
// 			NotBefore: jwt.NewNumericDate(time.Now()),
// 			Issuer:    "my-cool-app",
// 		},
// 	}

// 	// Membuat token dengan algoritma HS256
// 	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

// 	// Menandatangani token dengan secret key
// 	tokenString, err := token.SignedString(mySecretKey)
// 	if err != nil {
// 		return "", err
// 	}

// 	return tokenString, nil
// }

// // 2. Fungsi untuk Memvalidasi Token
// func ValidateJWT(tokenString string) (*MyCustomClaims, error) {
// 	// Parsing token
// 	token, err := jwt.ParseWithClaims(tokenString, &MyCustomClaims{}, func(t *jwt.Token) (interface{}, error) {
// 		// Pastikan algoritma yang digunakan sesuai (HS256)
// 		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
// 			return nil, fmt.Errorf("algoritma tidak sesuai: %v", t.Header["alg"])
// 		}
// 		return mySecretKey, nil
// 	})

// 	if err != nil {
// 		return nil, err
// 	}

// 	// Ekstrak data dari claims jika token valid
// 	if claims, ok := token.Claims.(*MyCustomClaims); ok && token.Valid {
// 		return claims, nil
// 	}

// 	return nil, fmt.Errorf("token tidak valid")
// }
