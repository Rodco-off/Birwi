package moex

type responseMinInfoSecurities struct {
	Securities []minInfoSecurities `json:"securities"`
}

type responseFullInfoSecurities struct {
	Securities []fullInfoSecurities   `json:"securities"`
	Marketdata []marketdataSecurities `json:"marketdata"`
}

type responseDescriptionSecurities struct {
	Description []descriptionItem `json:"description"`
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
	SECID        string  `json:"SECID"`
	BoardID      string  `json:"BOARDID"`
	ISIN         string  `json:"ISIN"`
	ShortName    string  `json:"SHORTNAME"`
	Type         string  `json:"SECTYPE"`
	Currency     string  `json:"CURRENCYID"`
	FaceUnit     string  `json:"FACEUNIT"`
	LotSize      int     `json:"LOTSIZE"`
	FaceValue    float64 `json:"FACEVALUE"`
	PrevPrice    float64 `json:"PREVPRICE"`
	MaturityDate string  `json:"MATDATE"`

	CurrentPrice   float64 `json:"-"`
	ChangeAbsolute float64 `json:"-"`
	ChangePercent  float64 `json:"-"`
	Volume         int     `json:"-"`
	QuotedUpdateAt string  `json:"-"`
}

type marketdataSecurities struct {
	SECID           string   `json:"SECID"`
	LAST            *float64 `json:"LAST"`
	VOLTODAY        *int     `json:"VOLTODAY"`
	SYSTIME         string   `json:"SYSTIME"`
	CHANGE          *float64 `json:"CHANGE"`
	LASTTOPREVPRICE *float64 `json:"LASTTOPREVPRICE"`
}

type descriptionItem struct {
	Name  string  `json:"name"`
	Value *string `json:"value"`
}
