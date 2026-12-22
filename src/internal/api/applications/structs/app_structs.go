package structs

// Apps are all the application a user can add
// We support those apps with config and auto build
type App struct {
	Id          uint   `json:"AppId"`
	AppName     string `json:"AppName"`
	Description string `json:"Description"`
	Version     string `json:"Version"`
	LangId      uint   `json:"LanguageId"`
}
