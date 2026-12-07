package models

type AlertType string

const (
	AlertError   AlertType = "error"
	AlertSucess  AlertType = "success"
	AlertWarning AlertType = "warning"
)

type Alert struct {
	Type AlertType
	Code string
	Body interface{}
}
