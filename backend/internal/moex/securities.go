package moex

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const BASEURL = "https://iss.moex.com/iss/"
const COLUMNSMININFO = "secid,shortname,name,type,group,primary_boardid,isin"
const EXTENDEDON = "iss.json=extended"
const ONLYFULLINFO = "iss.only=securities,marketdata"
const ONLYDESCRIPTION = "iss.only=description"
const METAOFF = "iss.meta=off"

func (c *Client) GetMinInfoSecurities() ([]minInfoSecurities, error) {
	resp, err := c.Client.Get(fmt.Sprintf(
		"%ssecurities.json?%s&%s&securities.columns=%s",
		c.BaseURL, METAOFF, EXTENDEDON, COLUMNSMININFO))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Moex: status code %d", resp.StatusCode)
	}

	var blocks []responseMinInfoSecurities
	if err := json.NewDecoder(resp.Body).Decode(&blocks); err != nil {
		return nil, err
	}

	for _, b := range blocks {
		if len(b.Securities) > 0 {
			return b.Securities, nil
		}
	}
	return nil, errors.New("Securitiesblock not found")
}

func (c *Client) GetFullInfoSecurities(engine, market, board, ticker string) (fullInfoSecurities, error) {
	resp, err := c.Client.Get(fmt.Sprintf(
		"%sengines/%s/markets/%s/boards/%s/securities/%s.json?%s&%s&%s",
		c.BaseURL, engine, market, board, ticker, METAOFF, EXTENDEDON, ONLYFULLINFO))
	if err != nil {
		return fullInfoSecurities{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fullInfoSecurities{}, fmt.Errorf("Moex: status code %d", resp.StatusCode)
	}

	var blocks []responseFullInfoSecurities
	if err := json.NewDecoder(resp.Body).Decode(&blocks); err != nil {
		return fullInfoSecurities{}, err
	}

	var secs []fullInfoSecurities
	var md []marketdataSecurities
	for _, b := range blocks {
		if len(b.Securities) > 0 {
			secs = b.Securities
		}
		if len(b.Marketdata) > 0 {
			md = b.Marketdata
		}
	}
	if len(secs) == 0 {
		return fullInfoSecurities{}, errors.New("Securities block not found")
	}

	full := secs[0]
	if len(md) > 0 {
		m := md[0]
		if m.LAST != nil {
			full.CurrentPrice = *m.LAST
		}
		if m.CHANGE != nil {
			full.ChangeAbsolute = *m.CHANGE
		}
		if m.LASTTOPREVPRICE != nil {
			full.ChangePercent = *m.LASTTOPREVPRICE
		}
		if m.VOLTODAY != nil {
			full.Volume = *m.VOLTODAY
		}
		full.QuotedUpdateAt = m.SYSTIME
	}

	return full, nil
}

func (c *Client) GetDescriptionSecurities(ticker string) (uint, error) {
	resp, err := c.Client.Get(fmt.Sprintf(
		"%ssecurities/%s.json?%s&%s&%s",
		c.BaseURL, ticker, METAOFF, ONLYDESCRIPTION, EXTENDEDON))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("Moex: status code %d", resp.StatusCode)
	}

	var blocks []responseDescriptionSecurities
	if err := json.NewDecoder(resp.Body).Decode(&blocks); err != nil {
		return 0, err
	}

	var desc []descriptionItem
	for _, b := range blocks {
		if len(b.Description) > 0 {
			desc = b.Description
			break
		}
	}
	if desc == nil {
		return 0, errors.New("Description block not found")
	}

	for _, item := range desc {
		if item.Name != "EMITTER_ID" {
			continue
		}
		if item.Value == nil {
			return 0, errors.New("EMITTER_ID is null")
		}
		id, err := strconv.ParseUint(*item.Value, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("Parse EMITTER_ID: %w", err)
		}
		return uint(id), nil
	}

	return 0, errors.New("EMITTER_ID not found in description")
}

func GetEngineAndMarket(group string) (string, string, error) {
	parts := strings.SplitN(group, "_", 2)
	if len(parts) != 2 {
		return "", "", errors.New("Incorrect group format")
	}
	return parts[0], parts[1], nil
}
