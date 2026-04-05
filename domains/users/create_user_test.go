package users

import (
	"database/sql"
	"testing"

	// "github.com/MaraSystems/timesense/api"
	mockdb "github.com/MaraSystems/timesense/db/mock"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	"github.com/golang/mock/gomock"
)

func TestCreateUser(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) string
		checker func(res *pb.CreateUserResponse, err error)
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
			checker: func(res *pb.CreateUserResponse, err error) {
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
			checker: func(res *pb.CreateUserResponse, err error) {
				require.Error(t, err)
				require.Equal(t, ErrUserAlreadyExists, err)
			},
		},
		{
			name: "invalid email",
			builder: func(store *mockdb.MockStore) string {
				email := "invalid-email"
				return email
			},
			checker: func(res *pb.CreateUserResponse, err error) {
				require.Error(t, err)
				require.Equal(t, "invalid email address", err.Error())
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
			checker: func(res *pb.CreateUserResponse, err error) {
				require.Error(t, err)
				require.Equal(t, "internal server error: sql: connection is already closed", err.Error())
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

			handler := NewHandler(&utils.Config{}, store)
			req := &pb.CreateUserRequest{
				Email: email,
			}

			res, err := handler.CreateUserService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}
