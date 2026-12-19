package store

// User is one row of the users table. Names and passwords are kept only in Keycloak.
type User struct {
	ID         int    `gorm:"primaryKey"`
	KeycloakID string `gorm:"not null;unique"`

	IsAdmin bool `gorm:"-"` // comes from the token, see handlers.WithUser
}

// UserByKeycloakID returns the user with this id in Keycloak, and adds the user on the first request.
func UserByKeycloakID(keycloakID string) (User, error) {
	var user User
	result := db.Where("keycloak_id = ?", keycloakID).Limit(1).Find(&user)
	if result.Error != nil || result.RowsAffected == 1 {
		return user, result.Error
	}
	// Of two first requests at the same time, the database lets only one add the row. Both then read it.
	if err := db.Exec("INSERT INTO users (keycloak_id) VALUES (?) ON CONFLICT DO NOTHING", keycloakID).Error; err != nil {
		return User{}, err
	}
	err := db.Where("keycloak_id = ?", keycloakID).Take(&user).Error
	return user, err
}
