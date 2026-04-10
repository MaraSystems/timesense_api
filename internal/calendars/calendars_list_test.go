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

func randomCalendarList(count int) []db.Calendar {
	calendars := make([]db.Calendar, count)
	for i := 0; i < count; i++ {
		calendars[i] = randomCalendar()
	}
	return calendars
}

func TestListCalendars(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.ListCalendarsRequest)
		checker func(res *timesensev1.ListCalendarsResponse, err error)
	}{
		{
			name: "success_with_calendars",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.ListCalendarsRequest) {
				calendars := randomCalendarList(3)
				limit := int32(10)
				offset := int32(0)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().ListCalendars(gomock.Any(), db.ListCalendarsParams{
					OwnerID: user.ID,
					Limit:   limit + 1, // +1 for pagination
					Offset:  offset * limit,
				}).Return(calendars, nil)

				return authContext(context.Background(), user), &timesensev1.ListCalendarsRequest{
					Limit:  limit,
					Offset: offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Len(t, res.Data.Data, 3)
				require.False(t, res.Data.Next)
			},
		},
		{
			name: "success_with_pagination",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.ListCalendarsRequest) {
				// Need 12 items: 11 get returned (indices 0-10 where i > 10 is false)
				// and 12th item (index 11) triggers next=true since 11 > 10
				calendars := randomCalendarList(12)
				limit := int32(10)
				offset := int32(0)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().ListCalendars(gomock.Any(), db.ListCalendarsParams{
					OwnerID: user.ID,
					Limit:   limit + 1,
					Offset:  offset * limit,
				}).Return(calendars, nil)

				return authContext(context.Background(), user), &timesensev1.ListCalendarsRequest{
					Limit:  limit,
					Offset: offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Len(t, res.Data.Data, 10) // Indices 0-10 where i > 10 is false
				require.True(t, res.Data.Next)    // Index 11 triggered next=true
			},
		},
		{
			name: "success_empty_list",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.ListCalendarsRequest) {
				limit := int32(10)
				offset := int32(0)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().ListCalendars(gomock.Any(), db.ListCalendarsParams{
					OwnerID: user.ID,
					Limit:   limit + 1,
					Offset:  offset * limit,
				}).Return([]db.Calendar{}, nil)

				return authContext(context.Background(), user), &timesensev1.ListCalendarsRequest{
					Limit:  limit,
					Offset: offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Empty(t, res.Data.Data)
				require.False(t, res.Data.Next)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.ListCalendarsRequest) {
				limit := int32(10)
				offset := int32(0)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().ListCalendars(gomock.Any(), gomock.Any()).
					Return(nil, sql.ErrConnDone)

				return authContext(context.Background(), user), &timesensev1.ListCalendarsRequest{
					Limit:  limit,
					Offset: offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "unauthorized_no_token",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.ListCalendarsRequest) {
				return context.Background(), &timesensev1.ListCalendarsRequest{
					Limit:  10,
					Offset: 0,
				}
			},
			checker: func(res *timesensev1.ListCalendarsResponse, err error) {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, codes.Unauthenticated, st.Code())
			},
		},
		{
			name: "unauthorized_user_not_found",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.ListCalendarsRequest) {
				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(db.User{}, sql.ErrNoRows)

				return authContext(context.Background(), user), &timesensev1.ListCalendarsRequest{
					Limit:  10,
					Offset: 0,
				}
			},
			checker: func(res *timesensev1.ListCalendarsResponse, err error) {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, codes.Unauthenticated, st.Code())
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
			ctx, req := tc.builder(store, user)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})
			cache.FlushAll(context.Background())

			handler := NewHandler(config, store, cache)
			res, err := handler.ListCalendarService(ctx, req)
			tc.checker(res, err)
		})
	}
}
