package bet

type Status string

const (
	StatusPending Status = "pending"
	StatusGreen   Status = "green"
	StatusRed     Status = "red"
	StatusVoid    Status = "void"
)

func (s Status) IsValid() bool {
	switch s {
	case StatusPending, StatusGreen, StatusRed, StatusVoid:
		return true
	default:
		return false
	}
}

func (s Status) IsSettled() bool {
	return s == StatusGreen || s == StatusRed || s == StatusVoid
}
