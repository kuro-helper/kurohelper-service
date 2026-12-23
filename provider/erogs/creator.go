package erogs

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"kurohelperservice"
)

// Creator holds the profile and game credits of a single creator.
type Creator struct {
	ID              int    `json:"id"`
	Name            string `json:"name"`
	TwitterUsername string `json:"twitter_username"`
	Blog            string `json:"blog"`
	Pixiv           *int   `json:"pixiv"`
	Games           []struct {
		ID       int    `json:"id"`
		Gamename string `json:"gamename"`
		SellDay  string `json:"sellday"`
		Median   int    `json:"median"`
		CountAll int    `json:"count2"`
		DMM      string `json:"dmm"` // DMM product code used to build the cover image URL.
		Shokushu []struct {
			Shubetu           int    `json:"shubetu"`
			ShubetuDetail     int    `json:"shubetu_detail"`
			ShubetuDetailName string `json:"shubetu_detail_name"` // Empty when the role detail is null.
		} `json:"shokushu"` // A creator can have multiple roles in one game.
	} `json:"games"` // Games the creator worked on.
}

type CreatorList struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type CreatorGameStats struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	GameCount int    `json:"game_count"`
	Roles     []struct {
		Shubetu   int `json:"shubetu"`
		GameCount int `json:"game_count"`
	} `json:"roles"`
}

// Returns up to 200 creators whose names match any keyword.
func SearchCreatorListByKeyword(keywords []string) ([]CreatorList, error) {
	if len(keywords) == 0 {
		return nil, kurohelperservice.ErrSearchNoContent
	}

	// Combine the name filters with OR.
	keySQL := "WHERE "
	var keywordSQLList []string
	for _, k := range keywords {
		formatK := buildSearchStringSQL(k)
		if strings.TrimSpace(formatK) != "" {
			keywordSQLList = append(keywordSQLList, fmt.Sprintf("cr.name ILIKE '%s'", formatK))
		}
	}
	keySQL += strings.Join(keywordSQLList, " OR ")

	sql := buildCreatorListSQL(keySQL)

	jsonText, err := sendPostRequest(sql)
	if err != nil {
		return nil, err
	}

	var res []CreatorList
	err = json.Unmarshal([]byte(jsonText), &res)
	if err != nil {

		return nil, err
	}

	if len(res) == 0 {
		return nil, kurohelperservice.ErrSearchNoContent
	}

	return res, nil
}

// Returns the creators who worked on the specified games.
// Each game counts once per creator and once for each role they held in that game.
func SearchCreatorListByGameIDs(gameIDs []int) ([]CreatorGameStats, error) {
	if len(gameIDs) == 0 {
		return nil, kurohelperservice.ErrSearchNoContent
	}

	jsonText, err := sendPostRequest(buildCreatorListByGameIDsSQL(gameIDs))
	if err != nil {
		return nil, err
	}

	var res []CreatorGameStats
	if err := json.Unmarshal([]byte(jsonText), &res); err != nil {
		return nil, err
	}
	if len(res) == 0 {
		return nil, kurohelperservice.ErrSearchNoContent
	}
	return res, nil
}

// Use erogs id search single creator data.
func SearchCreatorByID(id int) (*Creator, error) {
	sql := buildCreatorSQL(fmt.Sprintf("WHERE cr.id = '%d'", id))

	jsonText, err := sendPostRequest(sql)
	if err != nil {
		return nil, err
	}

	var res Creator
	err = json.Unmarshal([]byte(jsonText), &res)
	if err != nil {
		return nil, err
	}

	return &res, nil
}

// Use kewords search single creator data.
func SearchCreatorByKeyword(keywords []string) (*Creator, error) {
	if len(keywords) == 0 {
		return nil, kurohelperservice.ErrSearchNoContent
	}

	// Combine the name filters with OR.
	keySQL := "WHERE "
	var keywordSQLList []string
	for _, k := range keywords {
		formatK := buildSearchStringSQL(k)
		if strings.TrimSpace(formatK) != "" {
			keywordSQLList = append(keywordSQLList, fmt.Sprintf("cr.name ILIKE '%s'", formatK))
		}
	}
	keySQL += strings.Join(keywordSQLList, " OR ")

	sql := buildCreatorSQL(keySQL)

	jsonText, err := sendPostRequest(sql)
	if err != nil {
		return nil, err
	}

	var res Creator
	err = json.Unmarshal([]byte(jsonText), &res)
	if err != nil {
		return nil, err
	}

	return &res, nil
}

func buildCreatorListByGameIDsSQL(gameIDs []int) string {
	ids := make([]string, len(gameIDs))
	for i, id := range gameIDs {
		ids[i] = strconv.Itoa(id)
	}

	// Since shubetu is required, a NULL from GROUPING SETS marks the creator's
	// total across all roles.
	return fmt.Sprintf(`
WITH counts AS (
    SELECT s.creater, s.shubetu, COUNT(DISTINCT s.game) AS game_count
    FROM shokushu s
    WHERE s.game IN (%s)
    GROUP BY GROUPING SETS ((s.creater), (s.creater, s.shubetu))
)
SELECT json_agg(row_to_json(c) ORDER BY c.id)
FROM (
    SELECT cr.id, cr.name,
           MAX(t.game_count) FILTER (WHERE t.shubetu IS NULL) AS game_count,
           json_agg(
               json_build_object('shubetu', t.shubetu, 'game_count', t.game_count)
               ORDER BY t.shubetu
           ) FILTER (WHERE t.shubetu IS NOT NULL) AS roles
    FROM counts t
    JOIN createrlist cr ON cr.id = t.creater
    GROUP BY cr.id, cr.name
) c;
`, strings.Join(ids, ","))
}

// builds a creator list query using keySQL as the WHERE clause.
func buildCreatorListSQL(keySQL string) string {
	return fmt.Sprintf(`
SELECT json_agg(row_to_json(c))
FROM (
    SELECT
        cr.id,
        cr.name
    FROM createrlist cr
    %s
    LIMIT 200
) AS c;
`, keySQL)
}

// build search creator sql
// Arguments:
//   - keySQL: A pre-constructed SQL WHERE-clause fragment.
func buildCreatorSQL(keySQL string) string {
	return fmt.Sprintf(`
SELECT row_to_json(c)
FROM (
    SELECT
        cr.id,
        cr.name,
        cr.twitter_username,
        cr.blog,
        cr.pixiv,
        (
            SELECT json_agg(game_data)
            FROM (
                SELECT
                    g.id,
                    g.gamename,
                    g.sellday,
                    g.median,
                    g.count2,
					g.DMM,
                    (
                        SELECT json_agg(
                            json_build_object(
                                'shubetu', s2.shubetu,
                                'shubetu_detail', s2.shubetu_detail,
                                'shubetu_detail_name', s2.shubetu_detail_name
                            )
                        )
                        FROM shokushu s2
                        WHERE s2.creater = cr.id
                          AND s2.game = g.id
                    ) AS shokushu
                FROM gamelist g
                WHERE EXISTS (
                    SELECT 1 
                    FROM shokushu s3
                    WHERE s3.creater = cr.id
                      AND s3.game = g.id
                )
                GROUP BY g.id, g.gamename, g.sellday, g.median, g.count2, g.DMM
            ) AS game_data
        ) AS games
    FROM createrlist cr
    %s
    LIMIT 1
) AS c;`, keySQL)
}
