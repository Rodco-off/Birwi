package moex

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/Rodco-off/Birwi/internal/repository"
)

const BASEURL = "https://iss.moex.com/iss/"
const COLUMNSMININFO = "secid,shortname,name,type,group,primary_boardid,isin,emitent_id"
const EXTENDEDON = "iss.json=extended"
const ONLYINFO = "iss.only=securities,marketdata"

type responseMinInfo struct {
	Securities []minInfoSecurity `json:"securities"`
}

type responseFullInfo struct {
	Security fullInfoSecurity `json:"securities"`
}

type minInfoSecurity struct {
	SECID          string `json:"secid"`
	ShortName      string `json:"shortname"`
	SECNAME        string `json:"name"`
	Type           string `json:"type"`
	Group          string `json:"group"`
	PrimaryBoardID string `json:"primary_boardid"`
	ISIN           string `json:"isin"`
}

type fullInfoSecurity struct {
	SECID        string  `json:"SECID"`
	BoardID      string  `json:"BOARDID"`
	ISIN         string  `json:"ISIN"`
	ShortName    string  `json:"SHORTNAME"`
	Type         string  `json:"SECTYPE"`
	Currency     string  `json:"CURRENCYID"`
	FaceUnit     string  `json:"FACEUNIT"`
	LotSize      int     `json:"LOTSIZE"`
	FaceValue    float64 `json:"FACEVALUE"`
	MaturityDate string  `json:"MATDATE"`
}

type MoexClient struct {
	client  *http.Client
	baseURL string
}

func NewMoexClient(client *http.Client) *MoexClient {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	return &MoexClient{
		client:  client,
		baseURL: BASEURL,
	}
}

func (c *MoexClient) getMinInfoSecurities() ([]minInfoSecurity, error) {
	resp, err := c.client.Get(fmt.Sprintf(
		"%ssecurities.json?iss.meta=off&%s&securities.columns=%s",
		c.baseURL, EXTENDEDON, COLUMNSMININFO))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var res responseMinInfo
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}

	return res.Securities, nil
}

func (c *MoexClient) getFullInfoSecurities(engine, market, board, ticker string) (fullInfoSecurity, error) {
	resp, err := c.client.Get(fmt.Sprintf(
		"%sengines/%s/markets/%s/boards/%s/securities/%s.json?iss.meta=off&%s&%s",
		c.baseURL, engine, market, board, ticker, EXTENDEDON, ONLYINFO))
	if err != nil {
		return fullInfoSecurity{}, err
	}
	defer resp.Body.Close()

	var res responseFullInfo
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return fullInfoSecurity{}, err
	}

	return res.Security, nil
}

func (c *MoexClient) WriteNewSecurities(repo *repository.SecurityRepository) error {
	minInfoSecurities, err := c.getMinInfoSecurities()
	if err != nil {
		log.Printf("Failed to retrieve data from %s", c.baseURL)
		return err
	}
	log.Printf("Data successfully taken from %s", c.baseURL)

	for _, minInfoSecurity := range minInfoSecurities {
		if !repo.CheckHaveSecurity(minInfoSecurity.SECID) {
			engine, market, err := GetEngineAndMarket(minInfoSecurity.Group)
			if err != nil {
				log.Print(err.Error())
				return err
			}

			fullInfoSecurity, err := c.getFullInfoSecurities(engine, market,
				minInfoSecurity.PrimaryBoardID,
				minInfoSecurity.SECID)

			_ = fullInfoSecurity
		}
	}
	return nil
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
