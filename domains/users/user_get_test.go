package users

import (
	"database/sql"
	"fmt"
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

func TestGetUser(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) string
		checker func(res *timesensev1.GetUserResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) string {
				email := utils.RandomEmail()
				id := utils.RandomInt(1, 100)

				store.EXPECT().GetUserByEmail(gomock.Any(), email).
					Return(db.User{ID: id, Email: email}, nil)
				return email
			},
			checker: func(res *timesensev1.GetUserResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "not_found",
			builder: func(store *mockdb.MockStore) string {
				email := utils.RandomEmail()

				store.EXPECT().GetUserByEmail(gomock.Any(), email).
					Return(db.User{}, sql.ErrNoRows)
				return email
			},
			checker: func(res *timesensev1.GetUserResponse, err error) {
				require.Error(t, err)
				require.Equal(t, ErrUserDoesNotExist, err)
			},
		},
		{
			name: "internal_server_error",
			builder: func(store *mockdb.MockStore) string {
				email := utils.RandomEmail()

				store.EXPECT().GetUserByEmail(gomock.Any(), email).
					Return(db.User{}, sql.ErrConnDone)
				return email
			},
			checker: func(res *timesensev1.GetUserResponse, err error) {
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
			email := tc.builder(store)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})

			cache.Del(t.Context(), fmt.Sprintf("users:%s", email))

			handler := NewHandler(config, store, cache)
			req := &timesensev1.GetUserRequest{
				Email: email,
			}

			res, err := handler.GetUserService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}
