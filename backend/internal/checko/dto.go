package checko

type responseMinInfoCompany struct {
	Data companies `json:"data"`
	Meta meta      `json:"meta"`
}
type responseFullInfoCompany struct {
	Data dataFullInfoCompany `json:"data"`
	Meta meta                `json:"meta"`
}

type companies struct {
	Companies []dataMinInfoCompany `json:"Записи"`
}

type dataMinInfoCompany struct {
	INN                 string `json:"ИНН"`
	OGRN                string `json:"ОГРН"`
	KPP                 string `json:"КПП"`
	Name                string `json:"НаимПолн"`
	ShortName           string `json:"НаимСокр"`
	Status              string `json:"Статус"`
	RegistrationDate    string `json:"ДатаРег"`
	RegistrationAddress string `json:"ЮрАдрес"`
}

type dataFullInfoCompany struct {
	Contact           contact        `json:"Контакты"`
	Region            region         `json:"Регион"`
	OKOPF             oKOPF          `json:"ОКОПФ"`
	IsSanctioned      bool           `json:"Санкции"`
	IsIllegalFinance  bool           `json:"НелегалФин"`
	HasDisqualified   bool           `json:"ДисквЛица"`
	HasMassManagement bool           `json:"МассРуковод"`
	HasMassFounders   bool           `json:"МассУчред"`
	OKVED             itemOKVED      `json:"ОКВЭД"`
	OKVEDsecondary    oKVEDsecondary `json:"ОКВЭДДоп"`
}

type meta struct {
	Status             string  `json:"status"`
	TodayRequestsCount int     `json:"today_request_count"`
	Balance            float64 `json:"balance"`
	Message            string  `json:"message"`
}

type contact struct {
	Website string   `json:"ВебСайт"`
	Phone   []string `json:"Тел"`
	Email   []string `json:"Емэйл"`
}

type region struct {
	Code string `json:"Код"`
	Name string `json:"Наим"`
}

type oKOPF struct {
	Code string `json:"Код"`
	Name string `json:"Наим"`
}

type itemOKVED struct {
	Code    string `json:"Код"`
	Name    string `json:"Наим"`
	Version string `json:"Версия"`
}

type oKVEDsecondary struct {
	Items []itemOKVED `json:"ОКВЭДДоп"`
}
