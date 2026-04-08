package users

import (
	"database/sql"
	"strings"
	"testing"

	mockdb "github.com/MaraSystems/timesense/db/mock"
	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	"github.com/golang/mock/gomock"
	"github.com/redis/go-redis/v9"
)

func TestLoginUser(t *testing.T) {
	password := "secretPassword123"
	hashedPassword, err := utils.HashPassword(password)
	require.NoError(t, err)

	user := db.User{
		ID:             1,
		Email:          "test@example.com",
		HashedPassword: hashedPassword,
	}

	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *timesensev1.LoginRequest
		checker func(res *timesensev1.LoginResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *timesensev1.LoginRequest {
				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)

				return &timesensev1.LoginRequest{
					Email:    user.Email,
					Password: password,
				}
			},
			checker: func(res *timesensev1.LoginResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Equal(t, user.ID, res.Data.User.Id)
				require.Equal(t, user.Email, res.Data.User.Email)
			},
		},
		{
			name: "user_not_found",
			builder: func(store *mockdb.MockStore) *timesensev1.LoginRequest {
				email := "nonexistent@example.com"
				store.EXPECT().GetUserByEmail(gomock.Any(), email).
					Return(db.User{}, sql.ErrNoRows)

				return &timesensev1.LoginRequest{
					Email:    email,
					Password: "anypassword",
				}
			},
			checker: func(res *timesensev1.LoginResponse, err error) {
				require.Error(t, err)
				require.Equal(t, ErrUserDoesNotExist, err)
			},
		},
		{
			name: "incorrect_password",
			builder: func(store *mockdb.MockStore) *timesensev1.LoginRequest {
				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)

				return &timesensev1.LoginRequest{
					Email:    user.Email,
					Password: "wrongpassword",
				}
			},
			checker: func(res *timesensev1.LoginResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "incorrect password"))
			},
		},
		{
			name: "internal_error_get_user",
			builder: func(store *mockdb.MockStore) *timesensev1.LoginRequest {
				email := "error@example.com"
				store.EXPECT().GetUserByEmail(gomock.Any(), email).
					Return(db.User{}, sql.ErrConnDone)

				return &timesensev1.LoginRequest{
					Email:    email,
					Password: "anypassword",
				}
			},
			checker: func(res *timesensev1.LoginResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			req := tc.builder(store)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})

			tokenMaker, err := utils.NewTokenMaker("12345678901234567890123456789012")
			require.NoError(t, err)

			handler := NewHandler(config, store, cache, tokenMaker)
			res, err := handler.LoginService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}