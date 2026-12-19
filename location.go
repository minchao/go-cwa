package cwa

var locations = []Location{
	{
		"宜蘭縣",
		[]DataSet{
			{FTW3DayYilanCounty, DataSetTypeFTW3Day},
			{FTW7DayYilanCounty, DataSetTypeFTW7Day},
		},
	},
	{
		"桃園市",
		[]DataSet{
			{FTW3DayTaoyuanCity, DataSetTypeFTW3Day},
			{FTW7DayTaoyuanCity, DataSetTypeFTW7Day},
		},
	},
	{
		"新竹縣",
		[]DataSet{
			{FTW3DayHsinchuCounty, DataSetTypeFTW3Day},
			{FTW7DayHsinchuCounty, DataSetTypeFTW7Day},
		},
	},
	{
		"苗栗縣",
		[]DataSet{
			{FTW3DayMiaoliCounty, DataSetTypeFTW3Day},
			{FTW7DayMiaoliCounty, DataSetTypeFTW7Day},
		},
	},
	{
		"彰化縣",
		[]DataSet{
			{FTW3DayChanghuaCounty, DataSetTypeFTW3Day},
			{FTW7DayChanghuaCounty, DataSetTypeFTW7Day},
		},
	},
	{
		"南投縣",
		[]DataSet{
			{FTW3DayNantouCounty, DataSetTypeFTW3Day},
			{FTW7DayNantouCounty, DataSetTypeFTW7Day},
		},
	},
	{
		"雲林縣",
		[]DataSet{
			{FTW3DayYunlinCounty, DataSetTypeFTW3Day},
			{FTW7DayYunlinCounty, DataSetTypeFTW7Day},
		},
	},
	{
		"嘉義縣",
		[]DataSet{
			{FTW3DayChiayiCounty, DataSetTypeFTW3Day},
			{FTW7DayChiayiCounty, DataSetTypeFTW7Day},
		},
	},
	{
		"屏東縣",
		[]DataSet{
			{FTW3DayPingtungCounty, DataSetTypeFTW3Day},
			{FTW7DayPingtungCounty, DataSetTypeFTW7Day},
		},
	},
	{
		"臺東縣",
		[]DataSet{
			{FTW3DayTaitungCounty, DataSetTypeFTW3Day},
			{FTW7DayTaitungCounty, DataSetTypeFTW7Day},
		},
	},
	{
		"花蓮縣",
		[]DataSet{
			{FTW3DayHualienCounty, DataSetTypeFTW3Day},
			{FTW7DayHualienCounty, DataSetTypeFTW7Day},
		},
	},
	{
		"澎湖縣",
		[]DataSet{
			{FTW3DayPenghuCounty, DataSetTypeFTW3Day},
			{FTW7DayPenghuCounty, DataSetTypeFTW7Day},
		},
	},
	{
		"基隆市",
		[]DataSet{
			{FTW3DayKeelungCity, DataSetTypeFTW3Day},
			{FTW7DayKeelungCity, DataSetTypeFTW7Day},
		},
	},
	{
		"新竹市",
		[]DataSet{
			{FTW3DayHsinchuCity, DataSetTypeFTW3Day},
			{FTW7DayHsinchuCity, DataSetTypeFTW7Day},
		},
	},
	{
		"嘉義市",
		[]DataSet{
			{FTW3DayChiayiCity, DataSetTypeFTW3Day},
			{FTW7DayChiayiCity, DataSetTypeFTW7Day},
		},
	},
	{
		"臺北市",
		[]DataSet{
			{FTW3DayTaipeiCity, DataSetTypeFTW3Day},
			{FTW7DayTaipeiCity, DataSetTypeFTW7Day},
		},
	},
	{
		"高雄市",
		[]DataSet{
			{FTW3DayKaohsiungCity, DataSetTypeFTW3Day},
			{FTW7DayKaohsiungCity, DataSetTypeFTW7Day},
		},
	},
	{
		"新北市",
		[]DataSet{
			{FTW3DayNewTaipeiCity, DataSetTypeFTW3Day},
			{FTW7DayNewTaipeiCity, DataSetTypeFTW7Day},
		},
	},
	{
		"臺中市",
		[]DataSet{
			{FTW3DayTaichungCity, DataSetTypeFTW3Day},
			{FTW7DayTaichungCity, DataSetTypeFTW7Day},
		},
	},
	{
		"臺南市",
		[]DataSet{
			{FTW3DayTainanCity, DataSetTypeFTW3Day},
			{FTW7DayTainanCity, DataSetTypeFTW7Day},
		},
	},
	{
		"連江縣",
		[]DataSet{
			{FTW3DayLienchiangCounty, DataSetTypeFTW3Day},
			{FTW7DayLienchiangCounty, DataSetTypeFTW7Day},
		},
	},
	{
		"金門縣",
		[]DataSet{
			{FTW3DayKinmenCounty, DataSetTypeFTW3Day},
			{FTW7DayKinmenCounty, DataSetTypeFTW7Day},
		},
	},
}

// Location maps a Taiwan county/city name to its township weather forecast datasets.
type Location struct {
	Name    string
	DataSet []DataSet
}

// DataSetType identifies whether a township forecast dataset covers 3 days or 1 week.
type DataSetType int

// DataSetType values.
const (
	DataSetTypeFTW3Day DataSetType = iota
	DataSetTypeFTW7Day
)

// DataSet describes a forecast dataset ID and its forecast range type.
type DataSet struct {
	Name string
	Type DataSetType
}

// FindLocationByName looks up a county/city's township forecast datasets by name.
func FindLocationByName(name string) (Location, error) {
	for _, location := range locations {
		if location.Name == name {
			return location, nil
		}
	}
	return Location{}, ErrLocationNotFound
}
