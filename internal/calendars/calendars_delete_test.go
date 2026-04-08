package calendars

import (
	"context"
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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestDeleteCalendar(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.DeleteCalendarRequest)
		checker func(res *timesensev1.DeleteCalendarResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.DeleteCalendarRequest) {
				cal := randomCalendar()
				cal.ID = id
				cal.OwnerID = user.ID

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(cal, nil)
				store.EXPECT().DeleteCalendar(gomock.Any(), id).
					Return(nil)

				return authContext(context.Background(), user), &timesensev1.DeleteCalendarRequest{Id: id}
			},
			checker: func(res *timesensev1.DeleteCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Calendar deleted successfully", res.Message)
			},
		},
		{
			name: "calendar_not_found",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.DeleteCalendarRequest) {
				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrNoRows)

				return authContext(context.Background(), user), &timesensev1.DeleteCalendarRequest{Id: id}
			},
			checker: func(res *timesensev1.DeleteCalendarResponse, err error) {
				require.Error(t, err)
				require.Equal(t, ErrCalendarDoesNotExist, err)
			},
		},
		{
			name: "internal_error_on_get",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.DeleteCalendarRequest) {
				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrConnDone)

				return authContext(context.Background(), user), &timesensev1.DeleteCalendarRequest{Id: id}
			},
			checker: func(res *timesensev1.DeleteCalendarResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "internal_error_on_delete",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.DeleteCalendarRequest) {
				cal := randomCalendar()
				cal.ID = id
				cal.OwnerID = user.ID

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(cal, nil)
				store.EXPECT().DeleteCalendar(gomock.Any(), id).
					Return(sql.ErrConnDone)

				return authContext(context.Background(), user), &timesensev1.DeleteCalendarRequest{Id: id}
			},
			checker: func(res *timesensev1.DeleteCalendarResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "unauthorized_no_token",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.DeleteCalendarRequest) {
				return context.Background(), &timesensev1.DeleteCalendarRequest{Id: id}
			},
			checker: func(res *timesensev1.DeleteCalendarResponse, err error) {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, codes.Unauthenticated, st.Code())
			},
		},
		{
			name: "permission_denied_not_owner",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.DeleteCalendarRequest) {
				cal := randomCalendar()
				cal.ID = id
				cal.OwnerID = 999 // Different owner

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(cal, nil)

				return authContext(context.Background(), user), &timesensev1.DeleteCalendarRequest{Id: id}
			},
			checker: func(res *timesensev1.DeleteCalendarResponse, err error) {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, codes.PermissionDenied, st.Code())
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			user := testUser()
			id := utils.RandomInt(1000, 999999)
			ctx, req := tc.builder(store, user, id)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})
			cache.FlushAll(context.Background())

			handler := NewHandler(config, store, cache)
			res, err := handler.DeleteCalendarService(ctx, req)
			tc.checker(res, err)
		})
	}
}