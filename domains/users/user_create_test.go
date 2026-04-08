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

func TestCreateUser(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) string
		checker func(res *timesensev1.CreateUserResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) string {
				email := utils.RandomEmail()
				store.EXPECT().GetUserByEmail(gomock.Any(), email).
					Return(db.User{}, sql.ErrNoRows)

				store.EXPECT().CreateUser(gomock.Any(), email).
					Return(db.User{ID: 1, Email: email}, nil)

				return email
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

				store.EXPECT().CreateUser(gomock.Any(), email).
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

			handler := NewHandler(config, store, cache)
			req := &timesensev1.CreateUserRequest{
				Email: email,
			}

			res, err := handler.CreateUserService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}
