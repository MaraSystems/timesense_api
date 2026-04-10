package calendars

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	mockdb "github.com/MaraSystems/timesense/db/mock"
	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	"github.com/golang/mock/gomock"
	"github.com/redis/go-redis/v9"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestUpdateCalendar(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.UpdateCalendarRequest)
		checker func(res *timesensev1.UpdateCalendarResponse, err error)
	}{
		{
			name: "success_update_title",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.UpdateCalendarRequest) {
				existingCal := randomCalendar()
				existingCal.ID = id
				existingCal.OwnerID = user.ID

				updatedTitle := "Updated Title"
				updatedCal := existingCal
				updatedCal.Title = updatedTitle

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)
				store.EXPECT().ExecuteTx(gomock.Any(), gomock.Any()).
					Return(updatedCal, nil)

				title := updatedTitle
				return authContext(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id: id,

					Title:        &title,
					AllowOverlap: true,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Calendar updated successfully", res.Message)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "success_update_multiple_fields",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.UpdateCalendarRequest) {
				existingCal := randomCalendar()
				existingCal.ID = id
				existingCal.OwnerID = user.ID

				updatedCal := existingCal
				updatedCal.Title = "Updated"
				updatedCal.SlotDuration = 45

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)
				store.EXPECT().ExecuteTx(gomock.Any(), gomock.Any()).
					Return(updatedCal, nil)

				title := "Updated"
				slotDuration := int32(45)
				return authContext(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id: id,

					Title:        &title,
					SlotDuration: &slotDuration,
					AllowOverlap: true,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "success_with_overlap_check",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.UpdateCalendarRequest) {
				existingCal := randomCalendar()
				existingCal.ID = id
				existingCal.OwnerID = user.ID

				updatedCal := existingCal
				updatedCal.Title = "Updated"

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)
				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)
				store.EXPECT().ExecuteTx(gomock.Any(), gomock.Any()).
					Return(updatedCal, nil)

				title := "Updated"
				return authContext(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id: id,

					Title:        &title,
					AllowOverlap: false,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "overlap_error",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.UpdateCalendarRequest) {
				existingCal := randomCalendar()
				existingCal.ID = id
				existingCal.OwnerID = user.ID

				conflictingCal := randomCalendar()
				conflictingCal.Title = "Conflicting Calendar"

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)
				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{conflictingCal}, nil)

				title := "Updated"
				return authContext(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id: id,

					Title:        &title,
					AllowOverlap: false,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.Error(t, err)
				require.Equal(t, connect.CodeAlreadyExists, connect.CodeOf(err))
				require.True(t, strings.Contains(err.Error(), "calendar conflict"))
			},
		},
		{
			name: "calendar_not_found",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.UpdateCalendarRequest) {
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrNoRows)

				title := "Updated"
				return authContext(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id:           id,
					Title:        &title,
					AllowOverlap: true,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.Error(t, err)
				require.Equal(t, ErrCalendarDoesNotExist, err)
			},
		},
		{
			name: "internal_error_on_get",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.UpdateCalendarRequest) {
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrConnDone)

				title := "Updated"
				return authContext(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id:           id,
					Title:        &title,
					AllowOverlap: true,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "internal_error_on_update",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.UpdateCalendarRequest) {
				existingCal := randomCalendar()
				existingCal.ID = id
				existingCal.OwnerID = user.ID

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)
				store.EXPECT().ExecuteTx(gomock.Any(), gomock.Any()).
					Return(db.Calendar{}, sql.ErrConnDone)

				title := "Updated"
				return authContext(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id: id,

					Title:        &title,
					AllowOverlap: true,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "success_update_times",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.UpdateCalendarRequest) {
				existingCal := randomCalendar()
				existingCal.ID = id
				existingCal.OwnerID = user.ID

				updatedCal := existingCal
				updatedCal.StartTime = 600
				updatedCal.StopTime = 900

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)
				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)
				store.EXPECT().ExecuteTx(gomock.Any(), gomock.Any()).
					Return(updatedCal, nil)

				startTime := int32(600)
				stopTime := int32(900)
				return authContext(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id: id,

					StartTime:    &startTime,
					StopTime:     &stopTime,
					AllowOverlap: false,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "success_update_dates",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.UpdateCalendarRequest) {
				existingCal := randomCalendar()
				existingCal.ID = id
				existingCal.OwnerID = user.ID

				newLiveAt := time.Now().Add(48 * time.Hour)
				newExpireAt := time.Now().Add(72 * time.Hour)

				updatedCal := existingCal
				updatedCal.LiveAt = newLiveAt
				updatedCal.ExpireAt = newExpireAt

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)
				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)
				store.EXPECT().ExecuteTx(gomock.Any(), gomock.Any()).
					Return(updatedCal, nil)

				return authContext(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id: id,

					LiveAt:       timestamppb.New(newLiveAt),
					ExpireAt:     timestamppb.New(newExpireAt),
					AllowOverlap: false,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "success_update_weekdays",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.UpdateCalendarRequest) {
				existingCal := randomCalendar()
				existingCal.ID = id
				existingCal.OwnerID = user.ID

				updatedCal := existingCal
				updatedCal.WeekDays = []int32{1, 3, 5} // Mon, Wed, Fri

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)
				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)
				store.EXPECT().ExecuteTx(gomock.Any(), gomock.Any()).
					Return(updatedCal, nil)

				return authContext(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id: id,

					WeekDays:     &timesensev1.WeekDays{Values: []int32{1, 3, 5}},
					AllowOverlap: false,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "unauthorized_no_token",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.UpdateCalendarRequest) {
				title := "Updated"
				return context.Background(), &timesensev1.UpdateCalendarRequest{
					Id:           id,
					Title:        &title,
					AllowOverlap: true,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.Error(t, err)
				require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
			},
		},
		{
			name: "permission_denied_not_owner",
			builder: func(store *mockdb.MockStore, user db.User, id int64) (context.Context, *timesensev1.UpdateCalendarRequest) {
				existingCal := randomCalendar()
				existingCal.ID = id
				existingCal.OwnerID = 999 // Different owner

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)

				title := "Updated"
				return authContext(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id: id,

					Title:        &title,
					AllowOverlap: true,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.Error(t, err)
				require.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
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
			res, err := handler.UpdateCalendarService(ctx, req)
			tc.checker(res, err)
		})
	}
}
