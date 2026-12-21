package moex

type responseMinInfoSecurities struct {
	Securities []minInfoSecurities `json:"securities"`
}

type responseFullInfoSecurities struct {
	Securities []fullInfoSecurities `json:"securities"`
}

type minInfoSecurities struct {
	SECID          string `json:"secid"`
	ShortName      string `json:"shortname"`
	SECNAME        string `json:"name"`
	Type           string `json:"type"`
	Group          string `json:"group"`
	PrimaryBoardID string `json:"primary_boardid"`
	ISIN           string `json:"isin"`
}

type fullInfoSecurities struct {
	SECID          string  `json:"SECID"`
	BoardID        string  `json:"BOARDID"`
	ISIN           string  `json:"ISIN"`
	ShortName      string  `json:"SHORTNAME"`
	Type           string  `json:"SECTYPE"`
	Currency       string  `json:"CURRENCYID"`
	FaceUnit       string  `json:"FACEUNIT"`
	LotSize        int     `json:"LOTSIZE"`
	FaceValue      float64 `json:"FACEVALUE"`
	CurrentPrice   float64 `json:"LAST"`
	PrevPrice      float64 `json:"PREVPRICE"`
	ChangePercent  float64 `json:"CHANGE"`
	Volume         int     `json:"VOLTODAY"`
	QuotedUpdateAt string  `json:"SYSTIME"`
	MaturityDate   string  `json:"MATDATE"`
	ChangePrecent  string  `json:"LASTTOPREVPRICE"`
}
