package auth

import (
	"context"
	"errors"
	"time"

	"github.com/Southclaws/fault"
	"github.com/google/uuid"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/middleware"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/sendgrid"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/user"
	errorUtil "github.com/shopxr-lib/hera-product-configurator-server/lib/errors"
	jwtutil "github.com/shopxr-lib/hera-product-configurator-server/lib/jwt"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/util"
	"golang.org/x/crypto/bcrypt"
)

type Module interface {
	RegisterUser(ctx context.Context, name string, email string, password string, role user.RoleType) (string, *user.User, error)
	LoginUser(ctx context.Context, email string, password string) (string, *user.User, error)
	ForgotPassword(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, resetToken string, newPassword string) (string, *user.User, error)
	ToggleApprove(ctx context.Context, userID string) (*user.User, error)
	ToggleSoftDeleteUser(ctx context.Context, userID string) (*user.User, error)
	GetProfile(ctx context.Context) (*user.User, error)
	GetUser(ctx context.Context, id *string, email *string) (*user.User, error)
	GetAllUsers(ctx context.Context, pagination *util.Pagination, filters *user.UserFilters) ([]*user.User, int, error)
}

type module struct {
	accessor        user.Accessor
	sendgridManager sendgrid.Manager
}

func (m *module) RegisterUser(ctx context.Context, name, email, password string, role user.RoleType) (string, *user.User, error) {

	existingUser, err := m.accessor.GetUser(ctx, nil, &email)
	if err == nil && existingUser != nil {
		return "", nil, fault.Wrap(errors.New("user with this email already exists"))
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", nil, fault.Wrap(err)
	}

	approved := role == user.RoleAdmin
	newUser := &user.User{
		ID:       uuid.New(),
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
		Role:     role,
		Approved: &approved,
	}

	createdUser, err := m.accessor.CreateUser(ctx, newUser)
	if err != nil {
		return "", nil, fault.Wrap(err)
	}

	token, err := jwtutil.GenerateToken(createdUser.ID.String(), string(role), string(email))
	if err != nil {
		return "", nil, fault.Wrap(err)
	}
	return token, createdUser, nil
}

func (m *module) LoginUser(ctx context.Context, email, password string) (string, *user.User, error) {
	foundUser, err := m.accessor.GetUser(ctx, nil, &email)
	if err != nil {
		if errorUtil.IsErrRecordNotFound(err) {
			return "", nil, fault.Wrap(errors.New("invalid email or password"))
		}
		return "", nil, fault.Wrap(err)
	}

	if foundUser.DeletedAt != 0 {
		return "", nil, fault.Wrap(errors.New("your account has been temporarily disabled by the admin"))
	}

	if err := bcrypt.CompareHashAndPassword([]byte(foundUser.Password), []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return "", nil, fault.Wrap(errors.New("invalid email or password"))
		}
		return "", nil, fault.Wrap(err)
	}

	token, err := jwtutil.GenerateToken(foundUser.ID.String(), string(foundUser.Role), string(email))
	if err != nil {
		return "", foundUser, fault.Wrap(err)
	}

	return token, foundUser, nil
}

func (m *module) ForgotPassword(ctx context.Context, email string) error {
	foundUser, err := m.accessor.GetUser(ctx, nil, &email)
	if err != nil {
		if errorUtil.IsErrRecordNotFound(err) {
			return fault.Wrap(errors.New("invalid email"))
		}
		return fault.Wrap(err)
	}

	resetToken, err := jwtutil.GenerateResetToken(email)
	if err != nil {
		return fault.Wrap(errors.New("failed to generate reset token"))
	}

	if err := m.sendgridManager.SendResetLink(ctx, &sendgrid.SendParam{
		From: sendgrid.DefaultSender,
		To: sendgrid.Address{
			Name:  foundUser.Name,
			Email: foundUser.Email,
		},
		Subject: "Password Reset Request",
	}, resetToken); err != nil {
		return fault.Wrap(errors.New("failed to email user"))
	}
	return nil
}

func (m *module) ResetPassword(ctx context.Context, resetToken string, newPassword string) (string, *user.User, error) {
	email, err := jwtutil.ValidateResetToken(resetToken)
	if err != nil {
		return "", nil, fault.Wrap(err)
	}

	foundUser, err := m.GetUser(ctx, nil, &email)
	if err != nil {
		return "", nil, fault.Wrap(err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", nil, fault.Wrap(err)
	}

	foundUser.Password = string(hashedPassword)

	updatedUser, err := m.accessor.UpdateUser(ctx, foundUser)
	if err != nil {
		return "", nil, fault.Wrap(err)
	}

	token, err := jwtutil.GenerateToken(foundUser.ID.String(), string(foundUser.Role), foundUser.Email)
	if err != nil {
		return "", nil, fault.Wrap(err)
	}

	return token, updatedUser, nil
}

func (m *module) ToggleApprove(ctx context.Context, userID string) (*user.User, error) {
	foundUser, err := m.accessor.GetUser(ctx, &userID, nil)
	if err != nil {
		return nil, fault.Wrap(err)
	}

	if foundUser.Role != user.RoleSalesperson {
		return nil, fault.Wrap(errors.New("only salespeople need approval"))
	}

	approved := false
	if *foundUser.Approved {
		approved = false
	} else {
		approved = true
	}
	foundUser.Approved = &approved

	updatedUser, err := m.accessor.UpdateUser(ctx, foundUser)
	if err != nil {
		return nil, fault.Wrap(err)
	}
	return updatedUser, nil
}

func (m *module) ToggleSoftDeleteUser(ctx context.Context, userID string) (*user.User, error) {
	foundUser, err := m.accessor.GetUser(ctx, &userID, nil)
	if err != nil {
		return nil, fault.Wrap(err)
	}
	if foundUser.Role == user.RoleAdmin {
		return nil, fault.Wrap(errors.New("delete options not applicable for admin"))
	}

	if foundUser.DeletedAt == 0 {
		foundUser.DeletedAt = time.Now().Unix()
	} else {
		foundUser.DeletedAt = 0
	}

	updatedUser, err := m.accessor.UpdateUser(ctx, foundUser)
	if err != nil {
		return nil, fault.Wrap(err)
	}
	return updatedUser, nil
}

func (m *module) GetProfile(ctx context.Context) (*user.User, error) {
	userCtx, ok := middleware.UserFromContext(ctx)
	if !ok {
		return nil, fault.Wrap(errors.New("user not authenticated"))
	}
	user, err := m.accessor.GetUser(ctx, &userCtx.UserID, nil)
	if err != nil {
		return nil, fault.Wrap(err)
	}
	return user, nil
}

func (m *module) GetUser(ctx context.Context, id *string, email *string) (*user.User, error) {
	user, err := m.accessor.GetUser(ctx, id, email)
	if err != nil {
		return nil, fault.Wrap(err)
	}
	return user, nil
}

func (m *module) GetAllUsers(ctx context.Context, pagination *util.Pagination, filters *user.UserFilters) ([]*user.User, int, error) {
	var (
		users      []*user.User
		totalPages = 1
		err        error
	)

	users, totalPages, err = m.accessor.GetUsers(ctx, pagination, filters)
	if err != nil {
		return nil, 0, fault.Wrap(err)
	}
	return users, totalPages, nil
}

func NewModule(accessor user.Accessor, sendgridManager sendgrid.Manager) Module {
	return &module{
		accessor:        accessor,
		sendgridManager: sendgridManager,
	}
}
