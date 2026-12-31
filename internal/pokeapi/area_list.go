package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) ListAreas(areaName string) (AreasResp, error) {
	url := baseURL + "/location-area/" + areaName

	if val, ok := c.cache.Get(url); ok {
		areasResp := AreasResp{}
		err := json.Unmarshal(val, &areasResp)
		if err != nil {
			return AreasResp{}, err
		}
		return areasResp, nil
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return AreasResp{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return AreasResp{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return AreasResp{}, err
	}

	areasResp := AreasResp{}
	err = json.Unmarshal(data, &areasResp)
	if err != nil {
		return AreasResp{}, err
	}

	c.cache.Add(url, data)

	return areasResp, nil
}
