package service

import (
	"encoding/json"
	"io"
	"net/http"
)

func ListNamespaces() ([]string, error) {
	url := "https://kubernetes.default.svc.kube.dev.isi"
	response, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	namespaces := []string{}
	err = json.Unmarshal(responseData, &namespaces)
	if err != nil {
		return nil, err
	}

	return namespaces, nil
}
