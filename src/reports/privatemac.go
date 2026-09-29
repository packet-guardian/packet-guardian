package reports

import (
	"encoding/csv"
	"errors"
	"net/http"
	"strconv"

	"github.com/lfkeitel/verbose/v4"
	"github.com/packet-guardian/packet-guardian/src/common"
	"github.com/packet-guardian/packet-guardian/src/models/stores"
)

func init() {
	RegisterReport("private-devices", "Private MAC Addresses", privateMACReport)
}

type privateMACRow struct {
	Username, MAC string
}

func privateMACReport(e *common.Environment, w http.ResponseWriter, r *http.Request, stores stores.StoreCollection) error {
	op, has := r.URL.Query()["op"]
	if has && op[0] == "download-report" {
		return downloadPrivateMACReport(w, e)
	}

	pageNum := 1
	if page, _ := strconv.Atoi(r.URL.Query().Get("page")); page > 0 {
		pageNum = page
	}

	sql := `SELECT "mac","username",count(*) OVER() AS count FROM "device" WHERE "mac" REGEXP '^[0-9a-f][26ae]' ORDER BY "mac" ASC LIMIT ?,?;`
	blkDevRows, err := e.DB.Query(sql, (common.PageSize*pageNum)-common.PageSize, common.PageSize)
	if err != nil {
		e.Log.WithFields(verbose.Fields{
			"error":   err,
			"package": "reports:privatemac",
		}).Error("SQL statement failed")
		return errors.New("SQL Query Failed")
	}
	defer blkDevRows.Close()

	var devices []privateMACRow
	var totalCount int

	for blkDevRows.Next() {
		var macAddr, username string
		var count int
		if err := blkDevRows.Scan(&macAddr, &username, &count); err != nil {
			e.Log.WithFields(verbose.Fields{
				"error":   err,
				"package": "reports:privatemac",
			}).Error("Error scanning from SQL")
			continue
		}
		devices = append(devices, privateMACRow{
			Username: username,
			MAC:      macAddr,
		})
		totalCount = count
	}

	pageEnd := pageNum * common.PageSize
	if totalCount < pageEnd {
		pageEnd = totalCount
	}

	data := map[string]any{
		"devices": devices,

		"resultCnt":   totalCount,
		"page":        pageNum,
		"hasNextPage": pageNum*common.PageSize < totalCount,
		"pageStart":   ((pageNum - 1) * common.PageSize) + 1,
		"pageEnd":     pageEnd,
	}

	e.Views.NewView("admin-report-private-devices", r).Render(w, data)
	return nil
}

func downloadPrivateMACReport(w http.ResponseWriter, e *common.Environment) error {
	sql := `SELECT "id","mac","username" FROM "device" WHERE "mac" REGEXP '^[0-9a-f][26ae]' ORDER BY "mac" ASC;`
	blkDevRows, err := e.DB.Query(sql)
	if err != nil {
		e.Log.WithFields(verbose.Fields{
			"error":   err,
			"package": "reports:privatemac",
		}).Error("SQL statement failed")
		return errors.New("SQL Query Failed")
	}
	defer blkDevRows.Close()

	csvWriter := csv.NewWriter(w)
	csvWriter.Write([]string{"id", "mac", "username"})

	for blkDevRows.Next() {
		var macAddr, username string
		var id int

		if err := blkDevRows.Scan(&id, &macAddr, &username); err != nil {
			e.Log.WithFields(verbose.Fields{
				"error":   err,
				"package": "reports:privatemac",
			}).Error("Error scanning from SQL")
			continue
		}

		csvWriter.Write([]string{
			strconv.Itoa(id),
			macAddr,
			username,
		})
	}

	csvWriter.Flush()
	return csvWriter.Error()
}
