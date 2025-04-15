package user

import (
	"context"
	"errors"
	"time"

	"github.com/Southclaws/fault"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/util"
	"gorm.io/gorm"
)

type Accessor interface {
	GetUser(ctx context.Context, id *string, email *string) (*User, error)
	GetUsers(ctx context.Context, pagination *util.Pagination, filters *UserFilters) ([]*User, int, error)
	CreateUser(ctx context.Context, user *User) (*User, error)
	UpdateUser(ctx context.Context, user *User) (*User, error)
}

type accessor struct {
	db *gorm.DB
}

func NewAccessor(db *gorm.DB) Accessor {
	return &accessor{
		db: db,
	}
}

func (a *accessor) GetUser(ctx context.Context, id *string, email *string) (*User, error) {
	user := &User{}
	query := a.db.WithContext(ctx)

	if id != nil {
		query = query.Where("id = ?", *id)
	} else if email != nil {
		query = query.Where("email = ?", *email)
	} else {
		return nil, fault.Wrap(errors.New("either id or email must be provided"))
	}

	err := query.First(user).Error
	if err != nil {
		return nil, fault.Wrap(err)
	}

	return user, nil
}

func (a *accessor) GetUsers(ctx context.Context, pagination *util.Pagination, filters *UserFilters) ([]*User, int, error) {
	var (
		users      []*User
		totalCount int64
		queryDB    = a.db.WithContext(ctx).Model(&User{}).
				Select("id", "name", "email", "role", "approved", "deleted_at")
	)

	if filters != nil {
		if filters.Search != nil {
			search := *filters.Search
			queryDB = queryDB.Where("email ILIKE ?", "%"+search+"%")
		}
		if filters.Approved != nil {
			queryDB = queryDB.Where(&User{Approved: filters.Approved})
		}
		if filters.Deleted != nil {
			if *filters.Deleted {
				queryDB = queryDB.Where("deleted_at > 0")
			} else {
				queryDB = queryDB.Where(&User{DeletedAt: 0})
			}
		}
	}

	if err := queryDB.Count(&totalCount).Error; err != nil {
		return nil, 0, fault.Wrap(err)
	}

	if pagination != nil {
		offset := (pagination.Page - 1) * pagination.ItemsPerPage
		queryDB = queryDB.Offset(offset).Limit(pagination.ItemsPerPage)
	}

	if err := queryDB.Find(&users).Error; err != nil {
		return nil, 0, fault.Wrap(err)
	}

	if pagination != nil {
		totalPages := int((totalCount + int64(pagination.ItemsPerPage) - 1) / int64(pagination.ItemsPerPage))
		return users, totalPages, nil
	}

	return users, 1, nil
}

func (a *accessor) CreateUser(ctx context.Context, user *User) (*User, error) {
	user.CreatedAt = time.Now().Unix()
	if err := a.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, fault.Wrap(err)
	}
	return user, nil
}

func (a *accessor) UpdateUser(ctx context.Context, user *User) (*User, error) {
	updatedUser := &User{}
	user.UpdatedAt = time.Now().Unix()
	if err := a.db.WithContext(ctx).
		Select("name", "email", "password", "role", "approved", "updated_at", "deleted_at").
		Updates(user).Error; err != nil {
		return nil, fault.Wrap(err)
	}

	if err := a.db.WithContext(ctx).
		Where("id = ?", user.ID).
		First(updatedUser).Error; err != nil {
		return nil, fault.Wrap(err)
	}

	return updatedUser, nil
}
