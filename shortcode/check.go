package main

import (
	"errors"
	"net/url"
)

var ErrInvalidURL = errors.New("invalid url")

func parseAndValidate(raw string) (*url.URL, error) {
	if raw == "" {
		return nil, ErrInvalidURL
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, ErrInvalidURL
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, ErrInvalidURL
	}
	if u.Host == "" {
		return nil, ErrInvalidURL
	}
	return u, nil
}
