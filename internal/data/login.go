package data

type LoginData struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type AuthLoginResponse struct {
	Id     string   `json:"id"`
	Name   string   `json:"name"`
	Login  string   `json:"login"`
	Rights []string `json:"rights"`
}

type LoggedUser struct {
	Id    string `json:"id"`
	Login string `json:"login"`
	Name  string `json:"name"`
}
