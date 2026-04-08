package calendars

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	mockdb "github.com/MaraSystems/timesense/db/mock"
	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	"github.com/golang/mock/gomock"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestUpdateCalendar(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, id int64) *timesensev1.UpdateCalendarRequest
		checker func(res *timesensev1.UpdateCalendarResponse, err error)
	}{
		{
			name: "success_update_title",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.UpdateCalendarRequest {
				existingCal := randomCalendar()
				existingCal.ID = id

				updatedTitle := "Updated Title"
				updatedCal := existingCal
				updatedCal.Title = updatedTitle

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)

				store.EXPECT().UpdateCalendar(gomock.Any(), gomock.Any()).
					Return(updatedCal, nil)

				title := updatedTitle
				return &timesensev1.UpdateCalendarRequest{
					Id:           id,
					OwnerId:      existingCal.OwnerID,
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
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.UpdateCalendarRequest {
				existingCal := randomCalendar()
				existingCal.ID = id

				updatedCal := existingCal
				updatedCal.Title = "Updated"
				updatedCal.SlotDuration = 45

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)

				store.EXPECT().UpdateCalendar(gomock.Any(), gomock.Any()).
					Return(updatedCal, nil)

				title := "Updated"
				slotDuration := int32(45)
				return &timesensev1.UpdateCalendarRequest{
					Id:           id,
					OwnerId:      existingCal.OwnerID,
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
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.UpdateCalendarRequest {
				existingCal := randomCalendar()
				existingCal.ID = id

				updatedCal := existingCal
				updatedCal.Title = "Updated"

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)

				store.EXPECT().UpdateCalendar(gomock.Any(), gomock.Any()).
					Return(updatedCal, nil)

				title := "Updated"
				return &timesensev1.UpdateCalendarRequest{
					Id:           id,
					OwnerId:      existingCal.OwnerID,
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
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.UpdateCalendarRequest {
				existingCal := randomCalendar()
				existingCal.ID = id

				conflictingCal := randomCalendar()
				conflictingCal.Title = "Conflicting Calendar"

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{conflictingCal}, nil)

				title := "Updated"
				return &timesensev1.UpdateCalendarRequest{
					Id:           id,
					OwnerId:      existingCal.OwnerID,
					Title:        &title,
					AllowOverlap: false,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, codes.AlreadyExists, st.Code())
				require.True(t, strings.Contains(st.Message(), "calendar conflict"))
			},
		},
		{
			name: "calendar_not_found",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.UpdateCalendarRequest {
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrNoRows)

				title := "Updated"
				return &timesensev1.UpdateCalendarRequest{
					Id:           id,
					OwnerId:      utils.RandomInt(1, 100),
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
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.UpdateCalendarRequest {
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrConnDone)

				title := "Updated"
				return &timesensev1.UpdateCalendarRequest{
					Id:           id,
					OwnerId:      utils.RandomInt(1, 100),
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
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.UpdateCalendarRequest {
				existingCal := randomCalendar()
				existingCal.ID = id

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)

				store.EXPECT().UpdateCalendar(gomock.Any(), gomock.Any()).
					Return(db.Calendar{}, sql.ErrConnDone)

				title := "Updated"
				return &timesensev1.UpdateCalendarRequest{
					Id:           id,
					OwnerId:      existingCal.OwnerID,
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
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.UpdateCalendarRequest {
				existingCal := randomCalendar()
				existingCal.ID = id

				updatedCal := existingCal
				updatedCal.StartTime = 600
				updatedCal.StopTime = 900

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)

				store.EXPECT().UpdateCalendar(gomock.Any(), gomock.Any()).
					Return(updatedCal, nil)

				startTime := int32(600)
				stopTime := int32(900)
				return &timesensev1.UpdateCalendarRequest{
					Id:           id,
					OwnerId:      existingCal.OwnerID,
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
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.UpdateCalendarRequest {
				existingCal := randomCalendar()
				existingCal.ID = id

				newLiveAt := time.Now().Add(48 * time.Hour)
				newExpireAt := time.Now().Add(72 * time.Hour)

				updatedCal := existingCal
				updatedCal.LiveAt = newLiveAt
				updatedCal.ExpireAt = newExpireAt

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)

				store.EXPECT().UpdateCalendar(gomock.Any(), gomock.Any()).
					Return(updatedCal, nil)

				return &timesensev1.UpdateCalendarRequest{
					Id:           id,
					OwnerId:      existingCal.OwnerID,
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
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.UpdateCalendarRequest {
				existingCal := randomCalendar()
				existingCal.ID = id

				updatedCal := existingCal
				updatedCal.WeekDays = []int32{1, 3, 5} // Mon, Wed, Fri

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(existingCal, nil)

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)

				store.EXPECT().UpdateCalendar(gomock.Any(), gomock.Any()).
					Return(updatedCal, nil)

				return &timesensev1.UpdateCalendarRequest{
					Id:           id,
					OwnerId:      existingCal.OwnerID,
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
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			id := utils.RandomInt(1000, 999999)
			req := tc.builder(store, id)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})

			// Clear cache for this calendar before test
			cache.Del(context.Background(), "calendars:"+string(rune(id)))

			handler := NewHandler(config, store, cache)
			res, err := handler.UpdateCalendarService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}
