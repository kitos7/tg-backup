package repository

import (
	"database/sql"
	"fmt"

	"github.com/Masterminds/squirrel"

	"github.com/kitos7/tg-backup/internal/models"
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

type CreateAccountInput struct {
	Phone     string
	PhoneHash string
	Status    string
}

func (r *AccountRepository) Create(input CreateAccountInput) (*models.Account, error) {
	query := squirrel.Insert("accounts").
		Columns("phone", "phone_hash", "status").
		Values(input.Phone, input.PhoneHash, input.Status).
		PlaceholderFormat(squirrel.Dollar).
		Suffix("RETURNING id").
		RunWith(r.db)
	//TODO refactor this
	result, err := query.Query()
	if err != nil {
		return nil, fmt.Errorf("insert account: %w", err)
	}
	if !result.Next() {
		return nil, fmt.Errorf("insert account: %w", result.Err())
	}

	id := 0
	err = result.Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("get last insert id: %w", err)
	}

	return r.GetByID(id)
}

func (r *AccountRepository) GetByID(id int) (*models.Account, error) {
	var acc models.Account
	query := squirrel.Select(
		"id", "phone", "phone_hash", "status", "first_name", "last_name",
		"username", "telegram_id", "created_at", "authorized_at",
	).
		From("accounts").
		Where(squirrel.Eq{"id": id}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	err := query.QueryRow().Scan(
		&acc.ID, &acc.Phone, &acc.PhoneHash, &acc.Status,
		&acc.FirstName, &acc.LastName, &acc.Username, &acc.TelegramID,
		&acc.CreatedAt, &acc.AuthorizedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("account not found")
		}
		return nil, fmt.Errorf("query account: %w", err)
	}

	return &acc, nil
}

func (r *AccountRepository) GetByPhone(phone string) (*models.Account, error) {
	var acc models.Account
	query := squirrel.Select(
		"id", "phone", "phone_hash", "status", "first_name", "last_name",
		"username", "telegram_id", "created_at", "authorized_at",
	).
		From("accounts").
		Where(squirrel.Eq{"phone": phone}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	err := query.QueryRow().Scan(
		&acc.ID, &acc.Phone, &acc.PhoneHash, &acc.Status,
		&acc.FirstName, &acc.LastName, &acc.Username, &acc.TelegramID,
		&acc.CreatedAt, &acc.AuthorizedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("account not found")
		}
		return nil, fmt.Errorf("query account: %w", err)
	}

	return &acc, nil
}

type ListAccountsInput struct {
	Status *string
}

func (r *AccountRepository) List(input ListAccountsInput) ([]*models.Account, error) {
	baseQuery := squirrel.Select(
		"id", "phone", "phone_hash", "status", "first_name", "last_name",
		"username", "telegram_id", "created_at", "authorized_at",
	).
		From("accounts").
		OrderBy("created_at DESC").
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	if input.Status != nil {
		baseQuery = baseQuery.Where(squirrel.Eq{"status": *input.Status})
	}

	rows, err := baseQuery.Query()
	if err != nil {
		return nil, fmt.Errorf("query accounts: %w", err)
	}
	defer rows.Close()

	var accounts []*models.Account
	for rows.Next() {
		var acc models.Account
		if err := rows.Scan(
			&acc.ID, &acc.Phone, &acc.PhoneHash, &acc.Status,
			&acc.FirstName, &acc.LastName, &acc.Username, &acc.TelegramID,
			&acc.CreatedAt, &acc.AuthorizedAt,
		); err != nil {
			return nil, fmt.Errorf("scan account: %w", err)
		}
		accounts = append(accounts, &acc)
	}

	return accounts, nil
}

type UpdateAccountInput struct {
	ID           int
	Status       *string
	FirstName    *string
	LastName     *string
	Username     *string
	TelegramID   *int64
	AuthorizedAt *string
}

func (r *AccountRepository) Update(input UpdateAccountInput) error {
	updateBuilder := squirrel.Update("accounts").
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	if input.Status != nil {
		updateBuilder = updateBuilder.Set("status", *input.Status)
	}
	if input.FirstName != nil {
		updateBuilder = updateBuilder.Set("first_name", *input.FirstName)
	}
	if input.LastName != nil {
		updateBuilder = updateBuilder.Set("last_name", *input.LastName)
	}
	if input.Username != nil {
		updateBuilder = updateBuilder.Set("username", *input.Username)
	}
	if input.TelegramID != nil {
		updateBuilder = updateBuilder.Set("telegram_id", *input.TelegramID)
	}
	if input.AuthorizedAt != nil {
		updateBuilder = updateBuilder.Set("authorized_at", *input.AuthorizedAt)
	}

	updateBuilder = updateBuilder.Where(squirrel.Eq{"id": input.ID})

	_, err := updateBuilder.Exec()
	if err != nil {
		return fmt.Errorf("update account: %w", err)
	}

	return nil
}

func (r *AccountRepository) Delete(id int) error {
	query := squirrel.Delete("accounts").
		Where(squirrel.Eq{"id": id}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(r.db)

	_, err := query.Exec()
	if err != nil {
		return fmt.Errorf("delete account: %w", err)
	}
	return nil
}
