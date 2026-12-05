package handler

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

const defaultPageSize = 20
const maxPageSize = 100

func clampPageSize(size int) int {
	switch {
	case size <= 0:
		return defaultPageSize
	case size > maxPageSize:
		return maxPageSize
	default:
		return size
	}
}

func encodePageToken(sortValue, id string) string {
	if id == "" {
		return ""
	}
	payload := strconv.Itoa(len(sortValue)) + ":" + sortValue + ":" + id
	return base64.RawURLEncoding.EncodeToString([]byte(payload))
}

func decodePageToken(token string) (sortValue, id string, err error) {
	if token == "" {
		return "", "", nil
	}
	raw, decodeErr := base64.RawURLEncoding.DecodeString(token)
	if decodeErr != nil {
		return "", "", invalidPageToken(decodeErr)
	}
	lenStr, rest, ok := strings.Cut(string(raw), ":")
	if !ok {
		return "", "", invalidPageToken(errors.New("missing length prefix"))
	}
	sortLen, convErr := strconv.Atoi(lenStr)
	if convErr != nil {
		return "", "", invalidPageToken(convErr)
	}
	if sortLen < 0 || len(rest) < sortLen+1 || rest[sortLen] != ':' {
		return "", "", invalidPageToken(errors.New("malformed cursor framing"))
	}
	id = rest[sortLen+1:]
	if id == "" {
		return "", "", invalidPageToken(errors.New("cursor id is empty"))
	}
	return rest[:sortLen], id, nil
}

func invalidPageToken(cause error) error {
	apiErr := newAPIError(http.StatusBadRequest, "The request is invalid.", cause)
	apiErr.Details = []ErrorDetail{{Field: "pageToken", Reason: "is invalid"}}
	return apiErr
}
