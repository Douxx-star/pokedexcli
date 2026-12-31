package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) ListLocations(pageURL *string) (LocationsResp, error) {
	url := baseURL + "/location-area/"
	if pageURL != nil {
		url = *pageURL
	}
	if val, ok := c.cache.Get(url); ok {
		locationsResp := LocationsResp{}
		err := json.Unmarshal(val, &locationsResp)
		if err != nil {
			return LocationsResp{}, err
		}
		return locationsResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationsResp{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationsResp{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationsResp{}, err
	}

	locationsResp := LocationsResp{}
	err = json.Unmarshal(data, &locationsResp)
	if err != nil {
		return LocationsResp{}, err
	}
	c.cache.Add(url, data)
	return locationsResp, nil
}
