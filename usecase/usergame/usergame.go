package usergame

import (
	"kurohelperservice"
	"kurohelperservice/db"
	"kurohelperservice/provider/erogs"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type DiscordUser struct {
	ID   string
	Name string
}

var erogsGameIDPattern = regexp.MustCompile(`^e\d+$`)

// AddInWish preserves existing play status and other user-game fields.
func AddInWish(database *gorm.DB, user DiscordUser, game erogs.Game) error {
	return database.Transaction(func(tx *gorm.DB) error {
		userID, err := prepareRecord(tx, user, game)
		if err != nil {
			return err
		}
		return db.UpdateUserGameWishListMark(tx, userID, game.ID, true)
	})
}

// ValidateCompletionDate is also used before displaying the confirmation prompt.
func ValidateCompletionDate(completedAt *time.Time, now time.Time) error {
	if completedAt != nil && completedAt.After(now.AddDate(0, 0, 1)) {
		return kurohelperservice.ErrDateExceedsTomorrow
	}
	return nil
}

// AddHasPlayed preserves wishlist membership and other user-game fields.
func AddHasPlayed(database *gorm.DB, user DiscordUser, game erogs.Game, completedAt *time.Time) error {
	if err := ValidateCompletionDate(completedAt, time.Now()); err != nil {
		return err
	}
	return database.Transaction(func(tx *gorm.DB) error {
		userID, err := prepareRecord(tx, user, game)
		if err != nil {
			return err
		}
		return db.UpdateUserGameFinished(tx, userID, game.ID, completedAt)
	})
}

func FindGame(keyword string) (*erogs.Game, error) {
	return findGame(keyword, erogs.SearchGameByID, erogs.SearchGameByKeyword, kurohelperservice.ZhTwToJp)
}

func findGame(keyword string, byID func(int) (*erogs.Game, error), byKeyword func([]string) (*erogs.Game, error), translate func(string) string) (*erogs.Game, error) {
	var game *erogs.Game
	var err error
	if erogsGameIDPattern.MatchString(keyword) {
		id, parseErr := strconv.Atoi(keyword[1:])
		if parseErr != nil {
			return nil, parseErr
		}
		game, err = byID(id)
	} else {
		game, err = byKeyword([]string{keyword, translate(keyword)})
	}
	if err != nil {
		return nil, err
	}
	if game == nil {
		return nil, kurohelperservice.ErrSearchNoContent
	}
	return game, nil
}

// prepareRecord uses the caller's transaction so preparation and the final update
// either commit together or roll back together.
func prepareRecord(tx *gorm.DB, user DiscordUser, game erogs.Game) (int, error) {
	if strings.TrimSpace(user.ID) == "" || strings.TrimSpace(user.Name) == "" {
		return 0, db.ErrParameterNotFound
	}

	// 1. 確保 User 存在
	if err := db.EnsureDiscordUser(tx, user.ID, user.Name); err != nil {
		return 0, err
	}
	record, err := db.GetUserByDiscordID(tx, user.ID)
	if err != nil {
		return 0, err
	}

	// 2. 確保 Brand 存在
	// 新增欄位資料先用預設值
	if _, err := db.EnsureBrandErogs(tx, game.BrandID, game.BrandName, false, 0); err != nil {
		return 0, err
	}
	image := ""
	if strings.TrimSpace(game.DMM) != "" {
		image = erogs.MakeDMMImageURL(game.DMM)
	}

	// 3. 確保 Game 存在
	if _, err := db.EnsureGameErogs(tx, game.ID, game.Gamename, image, game.BrandID, game.Model); err != nil {
		return 0, err
	}

	// 4. 先確保有空殼資料，再更新願望清單標記
	if err := db.EnsureUserGame(tx, record.ID, game.ID); err != nil {
		return 0, err
	}
	return record.ID, nil // commit
}
