package types

type CliCommand struct {
	Name        string
	Description string
	Callback    func(c* Config, params []string) error
}
