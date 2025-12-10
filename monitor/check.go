package monitor

import (
	"context"
	"net/http"
)

func CheckService(ctx context.Context, service string) (bool, int, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", service, nil)
	if err != nil {
		return false, 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, 0, err
	}
	defer resp.Body.Close()

	return true, resp.StatusCode, err
}
