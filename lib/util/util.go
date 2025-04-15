package util

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/shopxr-lib/hera-product-configurator-server/lib/config"
)

type Pagination struct {
	Page         int
	ItemsPerPage int
}

func ParsePagination(r *http.Request, optional bool) *Pagination {
	var (
		page     = 1
		limit    = 10
		query    = r.URL.Query()
		pageStr  = query.Get("page")
		limitStr = query.Get("limit")
	)

	if optional && (pageStr == "" || limitStr == "") {
		return nil
	}

	if pageStr != "" {
		if parsedPage, err := strconv.Atoi(pageStr); err == nil && parsedPage > 0 {
			page = parsedPage
		} else if optional {
			return nil
		}
	}

	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		} else if optional {
			return nil
		}
	}

	return &Pagination{
		Page:         page,
		ItemsPerPage: limit,
	}
}

func ParseString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func ParseInt(s string) *int {
	if val, err := strconv.Atoi(s); err == nil {
		return &val
	}
	return nil
}

func ParseBool(s string) *bool {
	if val, err := strconv.ParseBool(s); err == nil {
		return &val
	}
	return nil
}

func BuildSessionLink(sessionKey string) string {
	baseUrl := config.GetConfiguratorUrl()
	u, err := url.Parse(baseUrl)
	if err != nil {
		return ""
	}
	q := u.Query()
	q.Set("session_key", sessionKey)
	u.RawQuery = q.Encode()
	return u.String()
}
