package config

import (
	"fmt"
	"net/url"

	"github.com/ethereum/go-ethereum/common"
)

const DefaultClefEndpoint = "http://host.docker.internal:8550"

type Clef struct {
	Endpoint            string `yaml:"endpoint"`
	IntermediateRelayer string `yaml:"intermediateRelayer"`
	NotesRelayer        string `yaml:"notesRelayer"`
	Automator           string `yaml:"automator"`
	FeeSigner           string `yaml:"feeSigner"`
}

func (c *Clef) defaults() {
	if c.Endpoint == "" {
		c.Endpoint = DefaultClefEndpoint
	}
}

func (c Clef) validate() error {
	parsed, err := url.Parse(c.Endpoint)
	if err != nil || parsed == nil || ((parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host == "") || (parsed.Scheme != "http" && parsed.Scheme != "https" && parsed.Scheme != "") {
		return fmt.Errorf("clef.endpoint %w", ErrInvalidURL)
	}
	for _, field := range []struct{ name, address string }{
		{"intermediateRelayer", c.IntermediateRelayer},
		{"notesRelayer", c.NotesRelayer},
		{"automator", c.Automator},
		{"feeSigner", c.FeeSigner},
	} {
		if field.address != "" && !common.IsHexAddress(field.address) {
			return fmt.Errorf("clef.%s is not a valid address", field.name)
		}
	}
	return nil
}

