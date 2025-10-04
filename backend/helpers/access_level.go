package helpers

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

func AccessLevelParser(accessLevel string) AccessLevel {
	c, ok := accessLevelMap[accessLevel]
	if !ok {
		return Employee
	}
	return c
}

const (
	Employee AccessLevel = iota
	Manager
	Finance
	CFO
	Director
)

// ! Rem all enums are in uppercase
var accessLevelStrings = []string{
	// "Admin",
	"Employee",
	"Manager",
	"Finance",
	"CFO",
	"Director",
}
