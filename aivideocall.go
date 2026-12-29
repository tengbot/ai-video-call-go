// Package aivideocall provides lightweight helpers and session configuration
// utilities for integrating with https://aivideocall.org/ — a browser-based
// 1-on-1 live AI video and voice call studio for interview coaching, language
// tutoring, everyday practice, and creative companion video chats.
package aivideocall

import (
	"fmt"
	"net/url"
	"strings"
)

// DefaultBaseURL is the canonical homepage for AIVideoCall.org.
const DefaultBaseURL = "https://aivideocall.org/"

// SessionMode describes supported live call modes.
type SessionMode string

const (
	// ModeVoiceOnly starts a voice-first call with the user camera off.
	ModeVoiceOnly SessionMode = "voice"
	// ModeVideoCall starts a 1-on-1 browser AI video call session.
	ModeVideoCall SessionMode = "video"
)

// UseCase identifies common coaching and practice scenarios.
type UseCase string

const (
	UseCaseInterviewCoaching UseCase = "interview-coaching"
	UseCaseLanguageTutoring  UseCase = "language-tutoring"
	UseCaseEverydayPractice  UseCase = "everyday-practice"
	UseCaseCreativeCompanion UseCase = "creative-companion"
)

// SessionConfig defines parameters for launching a live browser session link.
type SessionConfig struct {
	Mode      SessionMode
	UseCase   UseCase
	CameraOff bool
}

// DefaultConfig returns the recommended privacy-first default configuration
// (camera off, ready for a daily 30s free voice call trial with no subscription).
func DefaultConfig() SessionConfig {
	return SessionConfig{
		Mode:      ModeVoiceOnly,
		UseCase:   UseCaseLanguageTutoring,
		CameraOff: true,
	}
}

// Validate checks that the session configuration uses supported values.
func (c SessionConfig) Validate() error {
	switch c.Mode {
	case ModeVoiceOnly, ModeVideoCall:
	default:
		return fmt.Errorf("unsupported session mode: %q", c.Mode)
	}
	return nil
}

// BuildURL returns a clean URL pointing to AIVideoCall.org with optional mode hints.
func BuildURL(cfg SessionConfig) (string, error) {
	if err := cfg.Validate(); err != nil {
		return "", err
	}
	u, err := url.Parse(DefaultBaseURL)
	if err != nil {
		return "", err
	}
	q := u.Query()
	if cfg.Mode != "" {
		q.Set("mode", string(cfg.Mode))
	}
	if cfg.UseCase != "" {
		q.Set("topic", strings.TrimSpace(string(cfg.UseCase)))
	}
	if cfg.CameraOff {
		q.Set("camera", "off")
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}
