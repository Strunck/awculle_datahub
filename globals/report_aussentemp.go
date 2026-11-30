package globals

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type Rollup struct {
	Avg float64
	Min float64
	Max float64
}

type RollupString struct {
	Avg string
	Min string
	Max string
}

type victoriaQueryResponse struct {
	Status string             `json:"status"`
	Data   victoriaQueryData  `json:"data"`
	Stats  victoriaQueryStats `json:"stats"`
}

type victoriaQueryStats struct {
	SeriesFetched     string `json:"seriesFetched"`
	ExecutionTimeMsec int    `json:"executionTimeMsec"`
}

type victoriaQueryResult struct {
	Metric map[string]string `json:"metric"`
	Value  DataPoint         `json:"value"`
}

type victoriaQueryData struct {
	ResultType string                `json:"resultType"`
	Result     []victoriaQueryResult `json:"result"`
}

type victoriaQueryRangeResponse struct {
	Status string                 `json:"status"`
	Data   victoriaQueryRangeData `json:"data"`
	Stats  victoriaQueryStats     `json:"stats"`
}

type victoriaQueryRangeData struct {
	ResultType string                     `json:"resultType"`
	Result     []victoriaQueryRangeResult `json:"result"`
}

type victoriaQueryRangeResult struct {
	Metric map[string]string `json:"metric"`
	Values []DataPoint       `json:"values"`
}

type DataPoint struct {
	Timestamp int64  `json:"timestamp"` // or use custom unmarshaling
	Value     string `json:"value"`     // or use custom unmarshaling
}

func (dp *DataPoint) UnmarshalJSON(data []byte) error {
	var arr [2]any
	if err := json.Unmarshal(data, &arr); err != nil {
		return err
	}

	// Parse timestamp
	if ts, ok := arr[0].(float64); ok {
		dp.Timestamp = int64(ts)
	} else {
		log.Println("UnmarshalJSON DataPoint: timestamp not ok:", arr[0])
	}

	// Parse value
	if val, ok := arr[1].(string); ok {
		dp.Value = formatFlint1(val)
	}

	return nil
}

// queryAussentemp queries the db for a single day Aussentemp. It returns min, max, avg for the given "time"
func queryAussentemp(tsdb_url string, timeStr string) (rollupString RollupString, err error) {

	rollupString.Avg = "---"
	rollupString.Min = "---"
	rollupString.Max = "---"

	if !validateDateString(timeStr) {
		return rollupString, fmt.Errorf("invalid date string: %s", timeStr)
	} else {
		// set time to a UNIX represantation, considering the local timezone
		t, err := time.ParseInLocation("2006-01-02T15:04:05", timeStr+"T23:59:59", time.Local)
		if err != nil {
			return rollupString, fmt.Errorf("error parsing date string: %v", err)
		}
		timeStr = fmt.Sprintf("%d", t.Unix())
	}
	rquery := fmt.Sprintf("%s/api/v1/query?query=rollup(uvs_prozess_celsius{short='AussenTemp'})&step=1d&time=%s", tsdb_url, timeStr)
	// log.Println("queryaussentemp Query: ", rquery)
	res, err := http.Get(rquery)
	if err != nil {
		log.Println("queryaussentemp Error: ", err)
		return rollupString, fmt.Errorf("error querying metrics: %v", err)
	}
	defer res.Body.Close()

	// Read body
	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Println("queryaussentemp Error reading body: ", err)
		return rollupString, fmt.Errorf("error reading response body: %v", err)
	}
	// log.Println("queryaussentemp Body: ", string(body))

	// Process the response body to extract rollup values
	var vqr victoriaQueryResponse
	if err := json.Unmarshal(body, &vqr); err != nil {
		log.Println("queryaussentemp Error unmarshaling body: ", err)
		return rollupString, fmt.Errorf("error unmarshaling response body: %v", err)
	}

	// log.Println("queryaussentemp vqr: ", vqr)

	for _, vec := range vqr.Data.Result {
		// log.Println("queryaussentemp Processing result timestamp: ", vec.Value.Timestamp)
		// log.Println("queryaussentemp Processing result value: ", vec.Value.Value)
		switch vec.Metric["rollup"] {
		case "avg":
			rollupString.Avg = vec.Value.Value
		case "min":
			rollupString.Min = vec.Value.Value
		case "max":
			rollupString.Max = vec.Value.Value
		}
	}
	// DEBUG
	// log.Println("queryaussentemp Value: ", rollupString)
	return rollupString, nil
}

// queryRangeAussentemp queries the db for all Ausstemps Min, Max, and Averagewithin startDate and endDate.
// It will allways do a full day.
// it will return a map, where the key is the date in the format "2026-12-31" and
// the value contain min, avg, max
func queryRangeAussentemp(tsdb_url, startDate, endDate string) (map[string]RollupString, error) {

	rollos := make(map[string]RollupString)

	//DEBUG
	// log.Println("queryRangeAussentemp startDate: ", startDate, " endDate: ", endDate, " tsdb_url: ", tsdb_url)

	if !validateDateString(startDate) {
		return rollos, fmt.Errorf("invalid start date string: %s", startDate)
	} else {
		// set time to a UNIX represantation, considering the local timezone
		t, err := time.ParseInLocation("2006-01-02T15:04:05", startDate+"T00:00:00", time.Local)
		if err != nil {
			return rollos, fmt.Errorf("error parsing date string: %v", err)
		}
		startDate = fmt.Sprintf("%d", t.Unix())
	}

	if !validateDateString(endDate) {
		return rollos, fmt.Errorf("invalid end date string: %s", endDate)
	} else {
		// set time to a UNIX represantation, considering the local timezone
		t, err := time.ParseInLocation("2006-01-02T15:04:05", endDate+"T23:59:59", time.Local)
		if err != nil {
			return rollos, fmt.Errorf("error parsing date string: %v", err)
		}
		endDate = fmt.Sprintf("%d", t.Unix())
	}

	rangeQueryStr := fmt.Sprintf(
		"%s/api/v1/query_range?query=rollup(uvs_prozess_celsius{short='AussenTemp'})&step=1d&start=%s&end=%s",
		tsdb_url, startDate, endDate)
	// DEBUG
	// log.Println("queryRangeAussentemp: ", rangeQueryStr)

	res, err := http.Get(rangeQueryStr)
	if err != nil {
		log.Println("queryaussentemp Error: ", err)
		return rollos, fmt.Errorf("error querying metrics: %v", err)
	}
	defer res.Body.Close()

	// Read body
	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Println("queryaussentemp Error reading body: ", err)
		return rollos, fmt.Errorf("error reading response body: %v", err)
	}

	//DEBUG
	// log.Println("queryRangeAussentemp response body: ", string(body))
	// Process the response body
	var vqr victoriaQueryRangeResponse
	err = json.Unmarshal(body, &vqr)
	if err != nil {
		log.Println("queryaussentemp Error unmarshaling body: ", err)
		return rollos, fmt.Errorf("error unmarshaling response body: %v", err)
	}

	//First assert the response data
	if len(vqr.Data.Result) != 3 {
		return rollos, fmt.Errorf("queryaussentemp: expected number is 3, got: %s, len: %d", vqr.Stats.SeriesFetched, len(vqr.Data.Result))
	}

	// start with first result
	valCount := len(vqr.Data.Result[0].Values)
	if valCount < 1 {
		return rollos, fmt.Errorf("queryaussentemp: expected at least one value in the first result, got: %d", valCount)
	}
	for i := range valCount {
		// make a date string from the timestamp
		timestamp := vqr.Data.Result[0].Values[i].Timestamp
		dp := time.Unix(timestamp, 0)
		dateStr := fmt.Sprintf("%02d.%02d.%d", dp.Day(), dp.Month(), dp.Year())
		//DEBUG
		// log.Println("queryaussentemp: date string from timestamp: ", dateStr)
		var rr RollupString
		rr.assignValue(vqr.Data.Result[0].Metric["rollup"], vqr.Data.Result[0].Values[i].Value)
		rr.assignValue(vqr.Data.Result[1].Metric["rollup"], vqr.Data.Result[1].Values[i].Value)
		rr.assignValue(vqr.Data.Result[2].Metric["rollup"], vqr.Data.Result[2].Values[i].Value)

		rollos[dateStr] = rr
	}

	return rollos, nil
}

func (r *RollupString) assignValue(key string, value string) {
	switch key {
	case "avg":
		r.Avg = value
	case "min":
		r.Min = value
	case "max":
		r.Max = value
	}
}

// FOR DEBUGGING
// PathReportAussentemp ask the db for the metrics "uvs_prozess_celsius" and
// can return either min, max, avg for a single day or for multiple days.
// for a single day without "enddate" parameter, yesterday is returned,
// for "startdate" without "enddate" parameter, only that day is returned.
func (gs *GlobalState) PathReportAussentemp() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		endParam := r.URL.Query().Get("end")
		startParam := r.URL.Query().Get("start")

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if endParam == "" {
			// time.DateOnly yields a date string in the format "2006-01-02"
			endParam = time.Now().AddDate(0, 0, -1).Format(time.DateOnly)
		}

		var err error
		var rollupString RollupString
		var blob []byte

		// Case whitout startParam will only retrun for a single day
		if startParam == "" {
			rollupString, err = queryAussentemp(gs.Cfg.Metrics.Tsdb_Url, endParam)
			if err != nil {
				msg := fmt.Sprintf("Error querying aussentemp: %v", err)
				http.Error(w, msg, http.StatusInternalServerError)
				return
			}
			blob, err = json.Marshal(rollupString)
			if err != nil {
				http.Error(w, "Error marshaling response", http.StatusInternalServerError)
				return
			}
			// Otherwise return a map with rollups as a map
		} else {
			rollos, err := queryRangeAussentemp(gs.Cfg.Metrics.Tsdb_Url, startParam, endParam)
			if err != nil {
				msg := fmt.Sprintf("Error querying aussentemp: %v", err)
				http.Error(w, msg, http.StatusInternalServerError)
				return
			}
			blob, err = json.Marshal(rollos)
			if err != nil {
				http.Error(w, "Error marshaling response", http.StatusInternalServerError)
				return
			}
		}

		if _, err := w.Write(blob); err != nil {
			http.Error(w, "Error writing response", http.StatusInternalServerError)
			return
		}
	}
}
