package usergame

import (
	"errors"
	"kurohelperservice"
	"kurohelperservice/db"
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
func AddInWish(database *gorm.DB, user DiscordUser, game db.GameErogs) error {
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
func AddHasPlayed(database *gorm.DB, user DiscordUser, game db.GameErogs, completedAt *time.Time) error {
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

func FindGame(keyword string) (*db.GameErogs, error) {
	var game db.GameErogs
	if erogsGameIDPattern.MatchString(keyword) {
		id, err := strconv.Atoi(keyword[1:])
		if err != nil {
			return nil, err
		}
		game, err = db.GetGameErogsByID(db.Dbs.Preload("BrandErogs"), id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, kurohelperservice.ErrSearchNoContent
		}
		if err != nil {
			return nil, err
		}
	} else {
		for _, name := range []string{keyword, kurohelperservice.ZhTwToJp(keyword)} {
			if strings.TrimSpace(name) == "" {
				continue
			}
			pattern := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(name)
			games, err := db.SearchGameErogsByName(db.Dbs.Preload("BrandErogs"), "%"+pattern+"%", 1)
			if err != nil {
				return nil, err
			}
			if len(games) > 0 {
				game = games[0]
				break
			}
		}
		if game.ID == 0 {
			return nil, kurohelperservice.ErrSearchNoContent
		}
	}
	return &game, nil
}

// prepareRecord uses the caller's transaction so preparation and the final update
// either commit together or roll back together.
func prepareRecord(tx *gorm.DB, user DiscordUser, game db.GameErogs) (int, error) {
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

	// 確認使用者操作期間遊戲仍存在。
	if _, err := db.GetGameErogsByID(tx, game.ID); err != nil {
		return 0, err
	}

	// 確保使用者遊戲資料存在，再由呼叫端更新。
	if err := db.EnsureUserGame(tx, record.ID, game.ID); err != nil {
		return 0, err
	}
	return record.ID, nil // commit
}
