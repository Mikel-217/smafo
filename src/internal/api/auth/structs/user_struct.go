package structs

type User struct {
	UserId     uint   `json:"UserId"`
	UserName   string `json:"UserName"`
	UserPwHash string `json:"UserPw,omitempty"`
	Email      string `json:"Email"`
}

func (u *User) ToDbArgs() []any {
	return []any{
		u.UserName,
		u.UserPwHash,
		u.Email,
	}
}
