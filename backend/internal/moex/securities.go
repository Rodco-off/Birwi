package moex

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const BASEURL = "https://iss.moex.com/iss/"
const COLUMNSMININFO = "secid,shortname,name,type,group,primary_boardid,isin,emitent_id"
const EXTENDEDON = "iss.json=extended"
const ONLYINFO = "iss.only=securities,marketdata"

func (c *Client) GetMinInfoSecurities() ([]minInfoSecurities, error) {
	resp, err := c.Client.Get(fmt.Sprintf(
		"%ssecurities.json?iss.meta=off&%s&securities.columns=%s",
		c.BaseURL, EXTENDEDON, COLUMNSMININFO))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var res responseMinInfoSecurities
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}

	return res.Securities, nil
}

func (c *Client) GetFullInfoSecurities(engine, market, board, ticker string) (fullInfoSecurities, error) {
	resp, err := c.Client.Get(fmt.Sprintf(
		"%sengines/%s/markets/%s/boards/%s/securities/%s.json?iss.meta=off&%s&%s",
		c.BaseURL, engine, market, board, ticker, EXTENDEDON, ONLYINFO))
	if err != nil {
		return fullInfoSecurities{}, err
	}
	defer resp.Body.Close()

	var res responseFullInfoSecurities
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return fullInfoSecurities{}, err
	}

	return res.Securities[0], nil
}

func GetEngineAndMarket(group string) (string, string, error) {
	if strings.Contains(group, "_") {
		return "", "", errors.New("Incorrect format for receiving Group")
	}

	strs := strings.Split(group, "_")
	if len(strs) != 2 {
		return "", "", errors.New("Incorrect format for receiving Group")
	}

	return strs[0], strs[1], nil
}
