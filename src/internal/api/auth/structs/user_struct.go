package structs

type User struct {
	UserId     uint   `json:"UserId"`
	UserName   string `json:"UserName"`
	UserPwHash string `json:"UserPw,omitempty"`
	Email      string `json:"Email"`
}
