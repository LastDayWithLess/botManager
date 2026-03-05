package repository

import (
	"botmanager/models"
	"context"
	"database/sql"
	"fmt"
)

type Repository struct {
	db Pool
}

func NewRepository(db Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return r.db.GetPool().BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
}

func (r *Repository) CreateContext(ctx context.Context, userID int64, messageID int) error {
	tx, err := r.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("Error begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			if err := tx.Rollback(); err != nil {
				//логгировать
			}
		}
	}()

	query := `INSERT INTO context_bot (chat_id, message_id)
				VALUES ($1, $2)
				ON CONFLICT (chat_id) DO UPDATE SET
				message_id = EXCLUDED.message_id`

	_, err = tx.ExecContext(ctx, query, userID, messageID)
	if err != nil {
		return fmt.Errorf("error saving context: %w", err)
	}

	return tx.Commit()
}

func (r *Repository) GetContext(ctx context.Context, userID int64) (int, error) {
	var result int

	query := `SELECT message_id FROM context_bot WHERE chat_id = $1`

	err := r.db.GetPool().QueryRowContext(ctx, query, userID).Scan(&result)
	if err != nil {
		return 0, fmt.Errorf("error get context: %w", err)
	}

	return result, nil
}

// ==================================================Manager==================================================
func (r *Repository) CreateManager(ctx context.Context, manager *models.ManagerDTO) (*models.Manager, error) {
	var result models.Manager

	tx, err := r.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("Error begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			if err := tx.Rollback(); err != nil {
				//логгировать
			}
		}
	}()

	query := `INSERT INTO managers (user_id, username, is_active, is_available)
				VALUES($1, $2, $3, $4)
				ON CONFLICT (user_id) DO UPDATE SET
                  username = EXCLUDED.username,
                  is_active = EXCLUDED.is_active
				RETURNING id, user_id, username, is_active, is_available, added_at`

	err = tx.QueryRowContext(ctx,
		query,
		manager.UserID,
		manager.Username,
		manager.IsAvailable,
		manager.IsActive,
	).Scan(
		&result.ID,
		&result.UserID,
		&result.Username,
		&result.IsActive,
		&result.IsAvailable,
		&result.AddedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("Error create product: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("Error commit: %w", err)
	}

	return &result, nil
}

// Проверка пользователя на менеджера
func (r *Repository) IsManager(ctx context.Context, userID int64) (bool, error) {
	var result bool

	query := `SELECT 1 FROM managers WHERE user_id = $1`

	err := r.db.GetPool().QueryRowContext(ctx, query, userID).Scan(&result)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil // пользователь не менеджер
		}
		return false, fmt.Errorf("failed to check manager status: %w", err)
	}

	return result, nil
}

// активный и доступный менеджер(свободный менеджер сам будет ходить проверять пул)
func (r *Repository) IsActiveManager(ctx context.Context) ([]models.Manager, error) {
	var result []models.Manager

	query := `SELECT id, user_id, username, is_active, is_available, added_at
				FROM managers
				WHERE is_active = true AND is_available = true
				ORDER BY added_at ASC`
	rows, err := r.db.GetPool().QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query managers: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var manager models.Manager

		err := rows.Scan(
			&manager.ID,
			&manager.UserID,
			&manager.Username,
			&manager.IsActive,
			&manager.IsAvailable,
			&manager.AddedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan manager: %w", err)
		}

		result = append(result, manager)
	}

	return result, nil
}

// ==================================================User==================================================
func createRegistrationStates(ctx context.Context, tx *sql.Tx, user *models.RegistrationStates) (*models.UserDTO, error) {
	var result models.UserDTO

	query := `INSERT INTO registration_states (user_id, state, username, temp_name, temp_company, temp_position, temp_phone)
				VALUES($1, $2, $3, $4, $5, $6, $7)
				ON CONFLICT (user_id) DO UPDATE SET
				  state = EXCLUDED.state,
                  temp_name = COALESCE(EXCLUDED.temp_name, registration_states.temp_name),
				  temp_company = COALESCE(EXCLUDED.temp_company, registration_states.temp_company),
				  temp_position = COALESCE(EXCLUDED.temp_position, registration_states.temp_position),
				  temp_phone = COALESCE(EXCLUDED.temp_phone, registration_states.temp_phone)
				RETURNING user_id, username, temp_name, temp_company, temp_position, temp_phone`

	err := tx.QueryRowContext(ctx, query,
		user.UserID,
		user.State,
		user.Username,
		user.FullName,
		user.Company,
		user.Position,
		user.Phone,
	).Scan(
		&result.UserID,
		&result.Username,
		&result.FullName,
		&result.Company,
		&result.Position,
		&result.Phone,
	)

	if err != nil {
		return nil, fmt.Errorf("Error create RegistrationStates: %w", err)
	}

	return &result, nil
}

func (r *Repository) GetRegistrationStates(ctx context.Context, userID int64) (*models.RegistrationStates, error) {
	var result models.RegistrationStates

	query := `SELECT * FROM registration_states WHERE user_id = $1`

	err := r.db.GetPool().QueryRowContext(ctx, query, userID).Scan(
		&result.UserID,
		&result.State,
		&result.Username,
		&result.FullName,
		&result.Company,
		&result.Position,
		&result.Phone,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, fmt.Errorf("failed to get registration state: %w", err)
	}

	return &result, nil
}

func createUsersClear(ctx context.Context, tx *sql.Tx, user *models.UserDTO) (*models.User, error) {
	var result models.User

	query := `INSERT INTO users (user_id, username, full_name, company, position, phone)
				VALUES($1, $2, $3, $4, $5, $6)
				ON CONFLICT (user_id) DO UPDATE SET
                  username = EXCLUDED.username,
                  full_name = EXCLUDED.full_name,
                  company = EXCLUDED.company,
                  position = EXCLUDED.position,
                  phone = EXCLUDED.phone
				RETURNING id, user_id, username, full_name, company, position, phone, registered_at, status`

	err := tx.QueryRowContext(ctx, query,
		user.UserID,
		user.Username,
		user.FullName,
		user.Company,
		user.Position,
		user.Phone,
	).Scan(
		&result.ID,
		&result.UserID,
		&result.Username,
		&result.FullName,
		&result.Company,
		&result.Position,
		&result.Phone,
		&result.RegisteredAt,
		&result.Status,
	)

	if err != nil {
		return nil, fmt.Errorf("Error create product: %w", err)
	}

	return &result, nil
}

func deleteRegistrationStates(ctx context.Context, tx *sql.Tx, userID int64) error {
	query := `DELETE FROM registration_states 
				WHERE user_id = $1`

	_, err := tx.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("error deleting registration state: %w", err)
	}

	return nil
}

func (r *Repository) CompleteRegistration(ctx context.Context, user *models.RegistrationStates) (*models.User, error) {
	tx, err := r.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("Error begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			if err := tx.Rollback(); err != nil {
				//логгировать
			}
		}
	}()

	regState, err := createRegistrationStates(ctx, tx, user)
	if err != nil {
		return nil, err
	}

	if isComplete(regState) {
		result, err := createUsersClear(ctx, tx, regState)
		if err != nil {
			return nil, err
		}

		err = deleteRegistrationStates(ctx, tx, regState.UserID)
		if err != nil {
			return nil, err
		}

		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("Error commit: %w", err)
		}

		return result, nil
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("Error commit: %w", err)
	}

	return nil, nil
}

func isComplete(user *models.UserDTO) bool {
	return user.FullName != "" &&
		user.Company != "" &&
		user.Position != "" &&
		user.Phone != ""
}

func (r *Repository) ExistsUser(ctx context.Context, userID int64) (bool, error) {
	var result bool

	query := `SELECT 1 FROM users WHERE user_id = $1`

	err := r.db.GetPool().QueryRowContext(ctx, query, userID).Scan(&result)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, fmt.Errorf("failed to check user status: %w", err)
	}

	return result, nil
}

// ==================================================notifications_log==================================================
// все свободные заявки (не взятые менеджерами)
func (r *Repository) GetAllFreeRequests(ctx context.Context) ([]models.User, error) {
	var result []models.User

	query := `SELECT id, user_id, username, full_name, company, position, phone, registered_at
				FROM pending_users`

	rows, err := r.db.GetPool().QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query managers: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var user models.User

		err := rows.Scan(
			&user.ID,
			&user.UserID,
			&user.Username,
			&user.FullName,
			&user.Company,
			&user.Position,
			&user.Phone,
			&user.RegisteredAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan manager: %w", err)
		}

		result = append(result, user)
	}

	return result, nil
}
