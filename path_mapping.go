package main

import (
	"errors"
	"strings"
)

type pathMapping struct {
	remote string
	local  string
}

func newPathMapping(remote, local string) (pathMapping, error) {
	if remote == "" && local == "" {
		return pathMapping{}, nil
	}
	if remote == "" || local == "" {
		return pathMapping{}, errors.New("SABNZBD_REMOTE_PATH and SABNZBD_LOCAL_PATH must be set together")
	}
	return pathMapping{
		remote: strings.TrimRight(remote, "/"),
		local:  strings.TrimRight(local, "/"),
	}, nil
}

func (m pathMapping) translate(path string) string {
	if m.remote == "" {
		return path
	}
	if path == m.remote {
		return m.local
	}
	rest, found := strings.CutPrefix(path, m.remote+"/")
	if !found {
		return path
	}
	return m.local + "/" + rest
}
