package repository

import "gorm.io/gorm"

func checkFound(result *gorm.DB, errNotFound error) error {
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errNotFound
	}
	return nil
}
