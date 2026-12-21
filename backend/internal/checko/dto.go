package checko

type responseMinInfoCompany struct {
	Data companies `json:"data"`
	Meta Meta      `json:"meta"`
}
type responseFullInfoCompany struct {
	Data dataFullInfoCompany `json:"data"`
	Meta Meta                `json:"meta"`
}

type companies struct {
	Companies []dataMinInfoCompany `json:"Записи"`
}

type dataMinInfoCompany struct {
	INN       string `json:"ИНН"`
	OGRN      string `json:"ОГРН"`
	Name      string `json:"НаимПолн"`
	ShortName string `json:"НаимСокр"`
	Status    string `json:"Статус"`
}

type dataFullInfoCompany struct {
	INN                 string              `json:"ИНН"`
	OGRN                string              `json:"ОГРН"`
	KPP                 string              `json:"КПП"`
	Name                string              `json:"НаимПолн"`
	ShortName           string              `json:"НаимСокр"`
	RegistrationAddress RegistrationAddress `json:"ЮрАдрес"`
	Contact             Contact             `json:"Контакты"`
	Status              Status              `json:"Статус"`
	Region              Region              `json:"Регион"`
	OKOPF               OKOPF               `json:"ОКОПФ"`
	IsSanctioned        bool                `json:"Санкции"`
	IsIllegalFinance    bool                `json:"НелегалФин"`
	HasDisqualified     bool                `json:"ДисквЛица"`
	HasMassManagement   bool                `json:"МассРуковод"`
	HasMassFounders     bool                `json:"МассУчред"`
	RegistrationDate    string              `json:"ДатаРег"`
}

type Meta struct {
	Status             string  `json:"status"`
	TodayRequestsCount int     `json:"today_request_count"`
	Balance            float64 `json:"balance"`
	Message            string  `json:"message"`
}

type Contact struct {
	Website string   `json:"ВебСайт"`
	Phone   []string `json:"Тел"`
	Email   []string `json:"Емэйл"`
}

type Region struct {
	Code string `json:"Код"`
	Name string `json:"Наим"`
}

type OKOPF struct {
	Code string `json:"Код"`
	Name string `json:"Наим"`
}

type Status struct {
	Code string `json:"Код"`
	Name string `json:"Наим"`
}

type RegistrationAddress struct {
	Address string `json:"АдресРФ"`
}
