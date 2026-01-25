package apiclient

import (
	"encoding/json"
	"io"
	"net/http"
)

var FirstLocationURL = "https://pokeapi.co/api/v2/location-area/"

type Response struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
	} `json:"results"`
}

func GetLocationPage(url *string) ([]string, string, string) {
	res, err := http.Get(*url)
	if err != nil {
		return nil, "", ""
	}

	body, err := io.ReadAll(res.Body)
	defer res.Body.Close()

	if res.StatusCode > 299 || err != nil {
		return nil, "", ""
	}

	r := Response{}
	err = json.Unmarshal(body, &r)
	if err != nil {
		return nil, "", ""
	}

	results := []string{}
	for _, result := range r.Results {
		results = append(results, result.Name)
	}

	var next, prev string
	if r.Next != nil {
		next = *r.Next
	}
	if r.Previous != nil {
		prev = *r.Previous
	}

	return results, next, prev
}
