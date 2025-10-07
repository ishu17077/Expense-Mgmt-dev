package helpers

import "strings"

type Status int

var statusMap map[string]Status

func init() {
	statusMap = make(map[string]Status, len(statusStrings))
	for i, accessLevel := range accessLevelStrings {
		statusMap[accessLevel] = Status(i)
	}
}

func (status Status) ToString() string {
	if int(status) < 0 && int(status) >= len(accessLevelStrings) {
		return "PENDING"
	}
	return accessLevelStrings[status]
}

func StatusParser(status string) Status {
	status = strings.ToUpper(status)
	c, ok := statusMap[status]
	if !ok {
		return PENDING
	}
	return c
}

const (
	PENDING Status = iota
	REJECTED
	APPROVED
	NOT_REQUIRED
)

var statusStrings = []string{
	// "Admin",
	"PENDING",
	"REJECTED",
	"APPROVED",
	"NOT_REQUIRED",
}
