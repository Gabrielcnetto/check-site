package tools

import "net/http"

type Response struct {
	Url    string
	status int
}

func GetUrlStatus(url string) (statuscode Response, err error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Response{}, err
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return Response{}, err
	}
	return Response{
		status: resp.StatusCode,
		Url:    url,
	}, nil
}
