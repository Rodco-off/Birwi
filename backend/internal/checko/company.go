package checko

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/Rodco-off/Birwi/utils/helpers"
)

func (c *Client) GetCompanyFullInfo(inn string) (*dataFullInfoCompany, error) {
	queryParams := url.Values{}
	queryParams.Set("key", c.token)
	queryParams.Set("inn", inn)
	resp, err := c.client.Get(fmt.Sprintf("%scompany?%s", c.baseURL, queryParams.Encode()))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 429 {
		rateLimitError := RateLimitError{
			ResetAt: time.Now().Add(24 * time.Hour),
			Message: "Rate limit exceeded",
		}
		return nil, &rateLimitError
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Checko api error: status code %d", resp.StatusCode)
	}

	var res responseFullInfoCompany
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	if res.Meta.Status != "ok" {
		return nil, fmt.Errorf("Checko api error: %s", res.Meta.Message)
	}

	return &res.Data, nil
}

func (c *Client) GetCompanyMinInfo(emitentName string) (*dataMinInfoCompany, error) {
	emitentName = helpers.RemoveTypeCompanyFromName(emitentName)

	queryParams := url.Values{}
	queryParams.Set("key", c.token)
	queryParams.Set("by", "name")
	queryParams.Set("obj", "org")
	queryParams.Set("query", emitentName)
	queryParams.Set("active", "true")
	resp, err := c.client.Get(fmt.Sprintf("%ssearch?%s",
		c.baseURL, queryParams.Encode()))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 429 {
		rateLimitError := RateLimitError{
			ResetAt: time.Now().Add(24 * time.Hour),
			Message: "Rate limit exceeded",
		}
		return nil, &rateLimitError
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Checko api error: status code %d", resp.StatusCode)
	}

	var res responseMinInfoCompany
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	if res.Meta.Status != "ok" {
		return nil, fmt.Errorf("Checko api error: %s", res.Meta.Message)
	}

	for _, company := range res.Data.Companies {
		if strings.EqualFold(helpers.RemoveTypeCompanyFromName(company.ShortName), emitentName) {
			return &company, nil
		}
		normFull := helpers.RemoveTypeCompanyFromName(company.Name)
		if strings.EqualFold(normFull, emitentName) ||
			strings.HasPrefix(normFull, emitentName+" ") {
			return &company, nil
		}
	}

	return nil, fmt.Errorf("No active company found with name: %s", emitentName)
}
