//go:build !windows

package antigravity

type stubEnvRegistry struct{}

func newOSRegistry() envRegistry { return stubEnvRegistry{} }

func (stubEnvRegistry) Supported() bool                  { return false }
func (stubEnvRegistry) Get(string) (string, bool, error) { return "", false, nil }
func (stubEnvRegistry) Set(string, string) error         { return nil }
func (stubEnvRegistry) Delete(string) error              { return nil }
func (stubEnvRegistry) Broadcast() error                 { return nil }
func (stubEnvRegistry) MachineHas(string) bool           { return false }
