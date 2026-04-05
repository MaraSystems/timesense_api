package users

import (
	"database/sql"
	"testing"

	mockdb "github.com/MaraSystems/timesense/db/mock"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	"github.com/golang/mock/gomock"
)

func TestGetUser(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) int64
		checker func(res *pb.GetUserResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) int64 {
				email := utils.RandomEmail()
				id := utils.RandomInt(1, 100)

				store.EXPECT().GetUserById(gomock.Any(), id).
					Return(db.User{ID: id, Email: email}, nil)
				return id
			},
			checker: func(res *pb.GetUserResponse, err error) {
				require.NoError(t, err)
			},
		},
		{
			name: "not found",
			builder: func(store *mockdb.MockStore) int64 {
				email := utils.RandomEmail()
				id := utils.RandomInt(1, 100)

				store.EXPECT().GetUserById(gomock.Any(), id).
					Return(db.User{ID: id, Email: email}, sql.ErrNoRows)
				return id
			},
			checker: func(res *pb.GetUserResponse, err error) {
				require.Error(t, err)
				require.EqualError(t, err, ErrUserDoesNotExist.Error())
			},
		},
		{
			name: "internal server error",
			builder: func(store *mockdb.MockStore) int64 {
				email := utils.RandomEmail()
				id := utils.RandomInt(1, 100)

				store.EXPECT().GetUserById(gomock.Any(), id).
					Return(db.User{ID: id, Email: email}, sql.ErrConnDone)
				return id
			},
			checker: func(res *pb.GetUserResponse, err error) {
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
			id := tc.builder(store)

			server := NewHandler(&utils.Config{}, store)
			req := &pb.GetUserRequest{
				Id: id,
			}

			res, err := server.GetUserService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}
