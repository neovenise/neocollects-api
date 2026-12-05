package api

import "strings"

type ImageURLs struct {
	base string
}

func NewImageURLs(base string) ImageURLs {
	return ImageURLs{base: strings.TrimRight(base, "/")}
}

// Object returns the public URL of a storage key.
func (u ImageURLs) Object(key string) (string, bool) {
	if u.base == "" || key == "" {
		return "", false
	}
	return u.base + "/" + strings.TrimLeft(key, "/"), true
}

// Of returns the URL of an optional storage key, or nil.
func (u ImageURLs) Of(key *string) *string {
	if key == nil {
		return nil
	}
	if url, ok := u.Object(*key); ok {
		return &url
	}
	return nil
}
