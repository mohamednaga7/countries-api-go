package models

type Country struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type City struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Lat     string `json:"lat"`
	Lng     string `json:"lng"`
	Country string `json:"country"`
	Admin1  string `json:"admin1"`
	Admin2  string `json:"admin2"`
}
