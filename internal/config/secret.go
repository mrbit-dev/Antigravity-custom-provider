package config

import "os"

type Secret struct{ value string }

func SecretFromEnv(name string) Secret { return Secret{value: os.Getenv(name)} }
func (s Secret) Value() string         { return s.value }
func (s Secret) Present() bool         { return s.value != "" }
