package config

type Environment string

const (
	Development Environment = "development"
	Test        Environment = "test"
	Production  Environment = "production"
)

func (e Environment) IsValid() bool {
	switch e {
	case Development, Test, Production:
		return true
	}
	return false
}

func (e Environment) String() string {
	return string(e)
}
