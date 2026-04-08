package api

import (
	"context"
	"database/sql"
	"testing"

	mockdb "github.com/MaraSystems/timesense/db/mock"
	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	"github.com/golang/mock/gomock"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestCreateUserAPI(t *testing.T) {
	testCases := []struct {
		name    string
		req     *timesensev1.CreateUserRequest
		builder func(store *mockdb.MockStore)
		checker func(res *timesensev1.CreateUserResponse, err error)
	}{
		{
			name: "success",
			req: &timesensev1.CreateUserRequest{
				Email: utils.RandomEmail(),
			},
			builder: func(store *mockdb.MockStore) {
				store.EXPECT().GetUserByEmail(gomock.Any(), gomock.Any()).
					Return(db.User{}, sql.ErrNoRows)
				store.EXPECT().CreateUser(gomock.Any(), gomock.Any()).
					Return(db.User{ID: 1, Email: "test@example.com"}, nil)
			},
			checker: func(res *timesensev1.CreateUserResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "User created successfully", res.Message)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "email already exists",
			req: &timesensev1.CreateUserRequest{
				Email: utils.RandomEmail(),
			},
			builder: func(store *mockdb.MockStore) {
				store.EXPECT().GetUserByEmail(gomock.Any(), gomock.Any()).
					Return(db.User{ID: 1, Email: "existing@example.com"}, nil)
			},
			checker: func(res *timesensev1.CreateUserResponse, err error) {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, codes.AlreadyExists, st.Code())
			},
		},
		{
			name: "internal error",
			req: &timesensev1.CreateUserRequest{
				Email: utils.RandomEmail(),
			},
			builder: func(store *mockdb.MockStore) {
				store.EXPECT().GetUserByEmail(gomock.Any(), gomock.Any()).
					Return(db.User{}, sql.ErrNoRows)
				store.EXPECT().CreateUser(gomock.Any(), gomock.Any()).
					Return(db.User{}, sql.ErrConnDone)
			},
			checker: func(res *timesensev1.CreateUserResponse, err error) {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, codes.Internal, st.Code())
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			tc.builder(store)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})

			server, err := TestServer(store, cache)
			require.NoError(t, err)

			res, err := server.CreateUser(context.Background(), tc.req)
			tc.checker(res, err)
		})
	}
}

func TestGetUserAPI(t *testing.T) {
	testCases := []struct {
		name    string
		req     *timesensev1.GetUserRequest
		builder func(store *mockdb.MockStore)
		checker func(res *timesensev1.GetUserResponse, err error)
	}{
		{
			name: "success",
			req: &timesensev1.GetUserRequest{
				Email: "test-success@example.com",
			},
			builder: func(store *mockdb.MockStore) {
				store.EXPECT().GetUserByEmail(gomock.Any(), "test-success@example.com").
					Return(db.User{ID: 1, Email: "test-success@example.com"}, nil)
			},
			checker: func(res *timesensev1.GetUserResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "User retrieved successfully", res.Message)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "user_not_found",
			req: &timesensev1.GetUserRequest{
				Email: "test-notfound@example.com",
			},
			builder: func(store *mockdb.MockStore) {
				store.EXPECT().GetUserByEmail(gomock.Any(), "test-notfound@example.com").
					Return(db.User{}, sql.ErrNoRows)
			},
			checker: func(res *timesensev1.GetUserResponse, err error) {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, codes.Internal, st.Code())
			},
		},
		{
			name: "internal_error",
			req: &timesensev1.GetUserRequest{
				Email: "test-error@example.com",
			},
			builder: func(store *mockdb.MockStore) {
				store.EXPECT().GetUserByEmail(gomock.Any(), "test-error@example.com").
					Return(db.User{}, sql.ErrConnDone)
			},
			checker: func(res *timesensev1.GetUserResponse, err error) {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, codes.Internal, st.Code())
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			tc.builder(store)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})

			// Clear cache for this user before test
			cache.Del(context.Background(), "users:"+tc.req.Email)

			server, err := TestServer(store, cache)
			require.NoError(t, err)

			res, err := server.GetUser(context.Background(), tc.req)
			tc.checker(res, err)
		})
	}
}
