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
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestGetCalendarSlots(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, id int64) *timesensev1.GetCalendarSlotsRequest
		checker func(res *timesensev1.GetCalendarSlotsResponse, err error)
	}{
		{
			name: "success_with_multiple_slots_per_day",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.GetCalendarSlotsRequest {
				now := time.Now()
				cal := db.Calendar{
					ID:           id,
					OwnerID:      utils.RandomInt(1, 100),
					Title:        "Test Calendar",
					SlotDuration: 60,
					StartTime:    540,                          // 9:00 AM
					StopTime:     720,                          // 12:00 PM (3 hours = 3 slots)
					WeekDays:     []int32{0, 1, 2, 3, 4, 5, 6}, // All days (cron format: 0=Sun, 6=Sat)
					LiveAt:       now.Add(24 * time.Hour),
					ExpireAt:     now.Add(72 * time.Hour), // 2 days
				}

				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, nil)

				return &timesensev1.GetCalendarSlotsRequest{
					Id:       cal.ID,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(72 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetCalendarSlotsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				// Should have slots generated
				require.GreaterOrEqual(t, len(res.Data.Data), 3)
			},
		},
		{
			name: "success_with_multiple_days",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.GetCalendarSlotsRequest {
				now := time.Now()
				cal := db.Calendar{
					ID:           id,
					OwnerID:      utils.RandomInt(1, 100),
					Title:        "Test Calendar",
					SlotDuration: 30,
					StartTime:    540,                          // 9:00 AM
					StopTime:     600,                          // 10:00 AM (2 slots per day)
					WeekDays:     []int32{0, 1, 2, 3, 4, 5, 6}, // All days
					LiveAt:       now.Add(24 * time.Hour),
					ExpireAt:     now.Add(7 * 24 * time.Hour), // 1 week
				}

				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, nil)

				return &timesensev1.GetCalendarSlotsRequest{
					Id:       cal.ID,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(7 * 24 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetCalendarSlotsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				// Should have multiple slots across multiple days
				require.Greater(t, len(res.Data.Data), 0)
			},
		},
		{
			name: "success_with_request_range_smaller_than_calendar",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.GetCalendarSlotsRequest {
				now := time.Now()
				cal := db.Calendar{
					ID:           id,
					OwnerID:      utils.RandomInt(1, 100),
					Title:        "Test Calendar",
					SlotDuration: 60,
					StartTime:    540,
					StopTime:     600,
					WeekDays:     []int32{0, 1, 2, 3, 4, 5, 6},
					LiveAt:       now.Add(24 * time.Hour),
					ExpireAt:     now.Add(30 * 24 * time.Hour), // Calendar valid for 30 days
				}

				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, nil)

				// Request only 2 days
				return &timesensev1.GetCalendarSlotsRequest{
					Id:       cal.ID,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(72 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetCalendarSlotsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "calendar_not_found",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.GetCalendarSlotsRequest {
				now := time.Now()

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrNoRows)

				return &timesensev1.GetCalendarSlotsRequest{
					Id:       id,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(48 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetCalendarSlotsResponse, err error) {
				require.Error(t, err)
				require.Equal(t, ErrCalendarDoesNotExist, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.GetCalendarSlotsRequest {
				now := time.Now()

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrConnDone)

				return &timesensev1.GetCalendarSlotsRequest{
					Id:       id,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(48 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetCalendarSlotsResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "empty_slots_when_range_invalid",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.GetCalendarSlotsRequest {
				now := time.Now()
				cal := db.Calendar{
					ID:           id,
					OwnerID:      utils.RandomInt(1, 100),
					Title:        "Test Calendar",
					SlotDuration: 60,
					StartTime:    540,
					StopTime:     600,
					WeekDays:     []int32{0, 1, 2, 3, 4, 5, 6},
					LiveAt:       now.Add(24 * time.Hour),
					ExpireAt:     now.Add(48 * time.Hour),
				}

				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, nil)

				// Request with expireAt before liveAt (invalid range)
				return &timesensev1.GetCalendarSlotsRequest{
					Id:       cal.ID,
					LiveAt:   timestamppb.New(now.Add(48 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(24 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetCalendarSlotsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Empty(t, res.Data.Data)
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			// Use unique ID for each test to avoid cache collisions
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
			res, err := handler.GetCalendarSlotsService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}
