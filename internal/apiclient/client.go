package apiclient

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/LeeringFish/pokedexcli/internal/pokecache"
)

var FirstLocationURL = "https://pokeapi.co/api/v2/location-area/"
var cache = pokecache.NewCache(30000)

type Response struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
	} `json:"results"`
}

func GetLocationPage(url *string) ([]string, string, string) {
	cached, ok, prev, next := cache.Get(*url)
	var body []byte

	if ok {
		body = cached
	} else {
		res, err := http.Get(*url)
		if err != nil {
			return nil, "", ""
		}

		body, err = io.ReadAll(res.Body)
		defer res.Body.Close()

		if res.StatusCode > 299 || err != nil {
			return nil, "", ""
		}
	}

	r := Response{}
	err := json.Unmarshal(body, &r)
	if err != nil {
		return nil, "", ""
	}

	results := []string{}
	for _, result := range r.Results {
		results = append(results, result.Name)
	}

	if !ok && r.Next != nil {
		next = *r.Next

	}
	if !ok && r.Previous != nil {
		prev = *r.Previous
	}

	if !ok {
		if r.Next != nil {
			next = *r.Next
		}

		if r.Previous != nil {
			prev = *r.Previous
		}

		cache.Add(*url, body, next, prev)
	}

	return results, next, prev
}
