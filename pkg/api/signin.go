package api

import (
	"encoding/json"
	"net/http"
	"os"
)

type OkSignInResponse struct {
	Token string `json:"token"`
}

type ErrorSignInResponse struct {
	Err string `json:"error"`
}

type Password struct {
	Password string `json:"password"`
}

func signinHandler(response http.ResponseWriter, request *http.Request) {
	response.Header().Set("Content-Type", "application/json")

	var userPass Password
	err := json.NewDecoder(request.Body).Decode(&userPass)
	if err != nil {
		json.NewEncoder(response).Encode(ErrorSignInResponse{
			Err: "Password parsing error",
		})
		return
	}

	pass := os.Getenv("TODO_PASSWORD")

	if userPass.Password != pass {
		json.NewEncoder(response).Encode(ErrorSignInResponse{
			Err: "Wrong password",
		})
		return
	}

	token, err := createToken(userPass.Password)
	if err != nil {
		json.NewEncoder(response).Encode(ErrorSignInResponse{
			Err: "Unable to create a token: " + err.Error(),
		})
		return
	}

	json.NewEncoder(response).Encode(OkSignInResponse{
		Token: token,
	})
}
