package quality

import (
	"errors"
	"fmt"
)

type Profile struct {
	Name    string
	Allowed []Quality
	Cutoff  Quality
}

var (
	ErrNoAllowedQualities = errors.New("profile allows no qualities")
	ErrCutoffNotAllowed   = errors.New("profile cutoff quality is not in allowed qualities")
)

func (p Profile) Allows(q Quality) bool {
	for _, allowed := range p.Allowed {
		if q == allowed {
			return true
		}
	}
	return false
}

func (p Profile) MeetsCutoff(q Quality) bool {
	if q >= p.Cutoff {
		return true
	}
	return false
}

func (p Profile) IsUpgrade(current Quality, candidate Quality) bool {
	if !p.Allows(candidate) {
		return false
	}
	if p.MeetsCutoff(current) {
		return false
	}
	if candidate <= current {
		return false
	}
	return true
}

func (p Profile) Validate() error {
	if len(p.Allowed) == 0 {
		return fmt.Errorf("profile %q: %w", p.Name, ErrNoAllowedQualities)
	}
	if !p.Allows(p.Cutoff) {
		return fmt.Errorf("profile %q: %w", p.Name, ErrCutoffNotAllowed)
	}
	return nil
}

func DefaultProfile() Profile {
	return Profile{
		Name: "HD-1080p",
		Allowed: []Quality{
			HDTV720p,
			WEBRip720p,
			WEBDL720p,
			Bluray720p,
			HDTV1080p,
			WEBRip1080p,
			WEBDL1080p,
			Bluray1080p,
		},
		Cutoff: Bluray1080p,
	}
}
