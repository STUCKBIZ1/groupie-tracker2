package hook

import (
	"encoding/json"
	"io"
	"net/http"
)

func ApiCall(url string, typ any) (any, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, http.ErrHandlerTimeout
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(data, typ)
	if err != nil {
		return nil, err
	}

	return typ, nil
}
