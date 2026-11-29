package models

type LoginPayload struct {
	Identifier Identifier `json:"identifier"`
	Password   string     `json:"password"`
	Type       string     `json:"type"`
}

type Identifier struct {
	Type string `json:"type"`
	User string `json:"user"`
}

type LoginResponse struct {
	AccessToken string `json:"access_token"`
}

func BuildLoginPayload(username string, password string) LoginPayload {
	return LoginPayload{
		Identifier: Identifier{
			Type: "m.id.user",
			User: username,
		},
		Password: password,
		Type:     "m.login.password",
	}
}
