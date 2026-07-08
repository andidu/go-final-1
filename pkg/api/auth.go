package api

import (
	"fmt"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := LocalPassword
		if len(pass) > 0 {
			var token string
			cookie, err := r.Cookie("token")
			if err == nil {
				token = cookie.Value
			}
			var valid bool

			valid, err = validateToken(token)

			if err != nil || !valid {
				if err != nil {
					fmt.Println(err.Error())
				} else {
					fmt.Println("token invalid")
				}
				http.Error(w, "Authentification required: ", http.StatusUnauthorized)
				return
			}
		}
		next(w, r)
	})
}

func createToken(password string) (string, error) {
	claims := jwt.MapClaims{
		"password_sum": getSum(password),
	}
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := jwtToken.SignedString([]byte(password))
	if err != nil {
		fmt.Printf("failed to sign jwt: %s\n", err)
		return "", err
	}
	return signedToken, nil
}

func validateToken(token string) (bool, error) {
	pass := LocalPassword
	jwtToken, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		return []byte(pass), nil
	})
	if err != nil {
		return false, err
	}
	if !jwtToken.Valid {
		return false, nil
	}

	res, ok := jwtToken.Claims.(jwt.MapClaims)
	if !ok {
		return false, nil
	}

	passwordRaw := res["password_sum"]
	password, ok := passwordRaw.(string)
	if !ok {
		return false, nil
	}

	return password == getSum(pass), nil
}

func getSum(str string) string {
	sum := 0
	for _, ch := range str {
		sum += int(ch)
	}
	return fmt.Sprintf("%d", sum)
}
