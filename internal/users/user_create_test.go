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

func dummyUser(t *testing.T) db.User {
	password := utils.RandomString(8)
	hashedPassword, err := utils.HashPassword(password)
	require.NoError(t, err)

	user := db.User{
		Email:          utils.RandomEmail(),
		HashedPassword: hashedPassword,
	}

	return user
}

func TestCreateUser(t *testing.T) {
	user := dummyUser(t)

	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) string
		checker func(res *timesensev1.CreateUserResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) string {
				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(db.User{}, sql.ErrNoRows)

				store.EXPECT().CreateUser(gomock.Any(), gomock.Any()).
					Return(user, nil)

				return user.Email
			},
			checker: func(res *timesensev1.CreateUserResponse, err error) {
				require.NoError(t, err)
			},
		},
		{
			name: "email already exists",
			builder: func(store *mockdb.MockStore) string {
				email := utils.RandomEmail()

				store.EXPECT().GetUserByEmail(gomock.Any(), email).
					Return(db.User{ID: 1, Email: email}, nil)

				return email
			},
			checker: func(res *timesensev1.CreateUserResponse, err error) {
				require.Error(t, err)
				require.Equal(t, ErrUserAlreadyExists, err)
			},
		},
		{
			name: "internal server error",
			builder: func(store *mockdb.MockStore) string {
				email := utils.RandomEmail()
				store.EXPECT().GetUserByEmail(gomock.Any(), email).
					Return(db.User{}, sql.ErrNoRows)

				store.EXPECT().CreateUser(gomock.Any(), gomock.Any()).
					Return(db.User{}, sql.ErrConnDone)

				return email
			},
			checker: func(res *timesensev1.CreateUserResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "sql: connection is already closed"))
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			email := tc.builder(store)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})

			tokenMaker, err := utils.NewTokenMaker("12345678901234567890123456789012")
			require.NoError(t, err)

			handler := NewHandler(config, store, cache, tokenMaker)
			req := &timesensev1.CreateUserRequest{
				Email:    email,
				Password: "secret",
			}

			res, err := handler.CreateUserService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}
