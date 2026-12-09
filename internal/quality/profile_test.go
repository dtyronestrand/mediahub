package quality

import (
	"errors"
	"testing"
)

func TestProfileAllows(t *testing.T) {
	p := DefaultProfile()

	tests := []struct {
		name    string
		quality Quality
		want    bool
	}{
		{
			name:    "allowed quality",
			quality: WEBDL1080p,
			want:    true,
		},
		{
			name:    "above allowed range",
			quality: Bluray2160p,
			want:    false,
		},
		{
			name:    "below allowed range",
			quality: DVD,
			want:    false,
		},
		{
			name:    "unknown quality",
			quality: Unknown,
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := p.Allows(tt.quality); got != tt.want {
				t.Errorf("DefaultProfile().Allows(%v) = %v, want %v", tt.quality, got, tt.want)
			}
		})
	}
}

func TestProfileMeetsCutoff(t *testing.T) {
	p := DefaultProfile()

	tests := []struct {
		name    string
		quality Quality
		want    bool
	}{
		{
			name:    "below cutoff",
			quality: WEBDL1080p,
			want:    false,
		},
		{
			name:    "at cutoff",
			quality: Bluray1080p,
			want:    true,
		},
		{
			name:    "above cutoff",
			quality: Bluray2160p,
			want:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := p.MeetsCutoff(tt.quality); got != tt.want {
				t.Errorf("DefaultProfile().MeetsCutoff(%v) = %v, want %v", tt.quality, got, tt.want)
			}
		})
	}
}

func TestProfileIsUpgrade(t *testing.T) {
	p := DefaultProfile()
	p.Cutoff = WEBDL1080p

	tests := []struct {
		name      string
		current   Quality
		candidate Quality
		want      bool
	}{
		{
			name:      "worse to better, allowed, below cutoff",
			current:   HDTV720p,
			candidate: WEBRip1080p,
			want:      true,
		},
		{
			name:      "same quality",
			current:   HDTV1080p,
			candidate: HDTV1080p,
			want:      false,
		},
		{
			name:      "candidate worse than current",
			current:   WEBRip1080p,
			candidate: HDTV720p,
			want:      false,
		},
		{
			name:      "candidate not allowed",
			current:   HDTV720p,
			candidate: Bluray2160p,
			want:      false,
		},
		{
			name:      "current already meets cutoff",
			current:   WEBDL1080p,
			candidate: Bluray1080p,
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := p.IsUpgrade(tt.current, tt.candidate); got != tt.want {
				t.Errorf("Profile.IsUpgrade(%v, %v) = %v, want %v", tt.current, tt.candidate, got, tt.want)
			}
		})
	}
}

func TestProfileValidate(t *testing.T) {
	tests := []struct {
		name    string
		profile Profile
		wantErr error
	}{
		{
			name:    "default profile is valid",
			profile: DefaultProfile(),
			wantErr: nil,
		},
		{
			name: "empty allowed qualities",
			profile: Profile{
				Name:    "empty",
				Allowed: []Quality{},
				Cutoff:  Bluray1080p,
			},
			wantErr: ErrNoAllowedQualities,
		},
		{
			name: "cutoff outside allowed qualities",
			profile: Profile{
				Name:    "invalid-cutoff",
				Allowed: []Quality{HDTV720p, WEBDL1080p},
				Cutoff:  Bluray2160p,
			},
			wantErr: ErrCutoffNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.profile.Validate()
			if tt.wantErr == nil {
				if err != nil {
					t.Errorf("Validate() returned unexpected error: %v", err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Validate() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestDefaultProfileIndependentCopies(t *testing.T) {
	first := DefaultProfile()
	second := DefaultProfile()

	original := second.Allowed[0]
	first.Allowed[0] = Bluray2160p

	if second.Allowed[0] != original {
		t.Errorf("modifying first copy's Allowed[0] changed second copy from %v to %v", original, second.Allowed[0])
	}
}
