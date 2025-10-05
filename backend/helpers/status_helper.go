package helpers

type Status int

var statusMap map[string]Status

func init() {
	statusMap = make(map[string]Status, len(statusStrings))
	for i, accessLevel := range accessLevelStrings {
		statusMap[accessLevel] = Status(i)
	}
}

func (accessLevel Status) ToString() *string {
	if int(accessLevel) < 0 && int(accessLevel) >= len(accessLevelStrings) {
		return nil
	}
	return &accessLevelStrings[accessLevel]
}

func StatusParser(status string) Status {
	c, ok := statusMap[status]
	if !ok {
		return Status(Pending)
	}
	return c
}

const (
	// Admin AccessLevel = iota
	Pending AccessLevel = iota
	Rejected
	Accepted
)

var statusStrings = []string{
	// "Admin",
	"Pending",
	"Rejected",
	"Accepted",
}
