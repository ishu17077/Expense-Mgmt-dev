package helpers

import "strings"

type AccessLevel int

var accessLevelMap map[string]AccessLevel

func init() {
	accessLevelMap = make(map[string]AccessLevel, len(accessLevelStrings))
	for i, accessLevel := range accessLevelStrings {
		accessLevelMap[accessLevel] = AccessLevel(i)
	}
}

func (accessLevel AccessLevel) ToString() *string {
	if int(accessLevel) < 0 && int(accessLevel) >= len(accessLevelStrings) {
		return nil
	}
	return &accessLevelStrings[accessLevel]
}

func RoleParser(accessLevel string) AccessLevel {
	accessLevel = strings.ToUpper(accessLevel)
	c, ok := accessLevelMap[accessLevel]
	if !ok {
		return EMPLOYEE
	}
	return c
}

const (
	ADMIN AccessLevel = iota
	EMPLOYEE
	MANAGER
	FINANCE
	CFO
	DIRECTOR
)

// ! Rem all enums are in uppercase
var accessLevelStrings = []string{
	"ADMIN",
	"EMPLOYEE",
	"MANAGER",
	"FINANCE",
	"CFO",
	"DIRECTOR",
}
