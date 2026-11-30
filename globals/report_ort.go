package globals

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"
)

type ReportCsvLine struct {
	Datum   string `csv:"Datum"`
	RTavg   string `csv:"RTavg"`
	KTavg   string `csv:"KTavg"`
	Kzeit   string `csv:"Kzeit"`
	Ktakt   string `csv:"Ktakt"`
	ZT      string `csv:"ZT"`
	TW      string `csv:"TW"`
	CO2takt string `csv:"CO2takt"`
	O2takt  string `csv:"O2takt"`
	RTsoll  string `csv:"RTsoll"`
	RTmax   string `csv:"RTmax"`
	RTmin   string `csv:"RTmin"`
	KTmax   string `csv:"KTmax"`
	KTmin   string `csv:"KTmin"`
	O2max   string `csv:"O2max"`
	O2min   string `csv:"O2min"`
	CO2max  string `csv:"CO2max"`
	CO2min  string `csv:"CO2min"`
	LM      string `csv:"LM"`
	Frost   string `csv:"Frost"`
	Lzeit   string `csv:"Lzeit"`
	Avg     string `json:"avg"`
	Min     string `json:"min"`
	Max     string `json:"max"`
}

func (report *ReportData) lenAllOrt(idx int) int {
	return len(report.All[idx])
}

func (report *ReportData) getAllOrt(idx int) []ReportCsvLine {
	return report.All[idx]
}

// getReportWithRange return the all csv lines that fall between startKey and endKey. Format for startKey and endKey is "DD.MM.YYYY"
func (report *ReportData) getReportWithRange(idx int, endKey string, days time.Duration) (rsl []ReportCsvLine, err error) {
	// calculate how many
	daysCount := int(days.Hours() / 24)

	rsl = make([]ReportCsvLine, daysCount)

	// iterate over all and find Datum that matches endKey
	for k, el := range report.All[idx] {
		if el.Datum == endKey {
			// fill from endKey backwards for the number of days specified
			for i := range daysCount {
				rsl[daysCount-i-1] = report.All[idx][k-i]
			}
			break
		}
	}
	return rsl, nil
}

type ReportOrtResponse struct {
	Success     bool                    `json:"success"`
	Message     string                  `json:"message"`
	Raumnummer  string                  `json:"raumnummer"`
	Reportdatum string                  `json:"Reportdatum"`
	General     ReportGeneral           `json:"general"`
	Aussentemp  map[string]RollupString `json:"aussentemp"`
	Data        []ReportCsvLine         `json:"data"`
}

func (gs *GlobalState) OrtToJson(ort, query, startDate string) []byte {
	gs.Report.mu.Lock()
	defer gs.Report.mu.Unlock()

	// log.Printf("DEBUG OrtToJson called with ort: %s, query: %s, startDate: %s", ort, query, startDate)

	var err error
	var endDate string
	var ortPlus1 int
	var days time.Duration
	var repRes ReportOrtResponse
	var startDateString string

	repRes.General = gs.getGeneralReportInfo()

	switch query {
	case "wochenreport":
		days = 7 * 24 * time.Hour
	case "monatsreport":
		days = 31 * 24 * time.Hour
	case "zweiwochendiagramm":
		days = 14 * 24 * time.Hour
	case "zweiwochenreport":
		days = 14 * 24 * time.Hour
	}

	// Default to yesterday for the endDate String
	enddt := time.Now().Add(-24 * time.Hour)

	endDate = fmt.Sprintf("%02d.%02d.%4d", enddt.Day(), enddt.Month(), enddt.Year())
	// log.Printf("DEBUG OrtToJson: default endDate: %s\n", endDate)

	startdt, err := time.ParseInLocation(time.DateOnly, startDate, time.Local)
	if err != nil {
		startDateString = enddt.Add(-days).Local().Format(time.DateOnly)
		log.Printf("Invalid startDate, calculated: '%s' parameter. Using yesterday as endDate: %s", startDateString, endDate)
	} else {
		enddt = startdt.Add(days)
		endDate = fmt.Sprintf("%02d.%02d.%4d", enddt.Day(), enddt.Month(), enddt.Year())
		startDateString = startdt.Local().Format(time.DateOnly)
	}
	// log.Printf("DEBUG OrtToJson: startDate: %s, endDate: %s\n", startDateString, endDate)

	//
	ortPlus1, err = strconv.Atoi(ort)
	if err != nil {
		log.Println("Invalid ort parameter:", ort)
		return []byte("{\"success\":false,\"message\":\"invalid ort parameter\", \"data\":[]}")
	}
	// log.Println("Requested Report for Ort:", ort, "-> ortplus1:", ortPlus1)

	dlen := gs.Report.lenAllOrt(ortPlus1 - 1)
	// log.Println("Total Report Tage:", dlen)

	repRes.Data = make([]ReportCsvLine, dlen)

	// log.Println("Report Data Length:", dlen)
	if dlen == 0 {
		repRes.Success = false
		repRes.Message = "No report data available"

	} else { // Report data should be available

		if ortPlus1 > 0 && ortPlus1 <= dlen {
			anz := gs.Report.lenAllOrt(ortPlus1 - 1)

			repRes.Success = true
			repRes.Raumnummer = gs.Cfg.Plc.SWSettings.Raumnummer[ortPlus1-1]
			repRes.Message = "OK Anzahl Datensätze " + strconv.Itoa(anz)
			repRes.Reportdatum = fmt.Sprintf("%s", time.Now().Format("2.Jan 2006 15:04"))

			//repRes.Data = gs.Report.getAllOrt(ortPlus1 - 1)
			repRes.Data, err = gs.Report.getReportWithRange(ortPlus1-1, endDate, days)

			//repRes.Data = findReportData(repRes.Data, endDate)

		} else {
			repRes.Success = false
			repRes.Message = "Parameter Ort " + ort + " out of range, must be between 1 and " + strconv.Itoa(dlen)
			repRes.Data = gs.Report.getAllOrt(ortPlus1 - 1)
		}

		// Reformat response, O2/CO2-Takte no digits,  O2/CO2 Takte 2-digits
		for i, el := range repRes.Data {
			repRes.Data[i].O2takt = formatNoDigit(el.O2takt)
			repRes.Data[i].CO2takt = formatNoDigit(el.CO2takt)
			repRes.Data[i].CO2max = formatFlint2(el.CO2max)
			repRes.Data[i].CO2min = formatFlint2(el.CO2min)
			repRes.Data[i].O2max = formatFlint2(el.O2max)
			repRes.Data[i].O2min = formatFlint2(el.O2min)
		}

	}

	aussentemp, err := queryRangeAussentemp(gs.Cfg.Metrics.Tsdb_Url, startDateString, enddt.Format(time.DateOnly))
	if err != nil {
		log.Println("Error querying Aussentemp:", err)
		repRes.Aussentemp = make(map[string]RollupString)
	}
	repRes.Aussentemp = aussentemp

	// Append the ausstempe min, max, avg to the report data
	for i, d := range repRes.Data {
		if val, ok := aussentemp[d.Datum]; ok {
			repRes.Data[i].Avg = val.Avg
			repRes.Data[i].Min = val.Min
			repRes.Data[i].Max = val.Max
		}
	}

	res, err := json.MarshalIndent(repRes, "", "  ")
	if err != nil {
		log.Println("Error marshalling ReportOrtResponse to JSON:", err)
		return []byte("{\"success\":false,\"message\":\"error marshalling ReportOrtResponse to JSON\", \"data\":[]}")
	}
	return res
}
