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

const (
	// Admin AccessLevel = iota
	Manager AccessLevel = iota
	Finance
	Director
)

var accessLevelStrings = []string{
	// "Admin",
	"Manager",
	"Finance",
	"Director",
}
