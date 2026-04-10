package appointments

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	mockdb "github.com/MaraSystems/timesense/db/mock"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/internal/calendars"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	"github.com/golang/mock/gomock"
	"github.com/redis/go-redis/v9"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestGetAppointmentSlots(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, id int64) *timesensev1.GetAppointmentSlotsRequest
		checker func(res *timesensev1.GetAppointmentSlotsResponse, err error)
	}{
		{
			name: "success_with_multiple_slots",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.GetAppointmentSlotsRequest {
				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(72 * time.Hour)

				cal := db.Calendar{
					ID:           id,
					OwnerID:      utils.RandomInt(1, 100),
					Title:        "Test Calendar",
					SlotDuration: 30,
					StartTime:    540, // 9:00 AM
					StopTime:     600, // 10:00 AM
					WeekDays:     []int32{0, 1, 2, 3, 4, 5, 6},
					LiveAt:       liveAt,
					ExpireAt:     expireAt,
				}

				apt := db.Appointment{
					ID:         id,
					CalendarID: cal.ID,
					BookerID:   utils.RandomInt(1, 100),
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       []int32{0, 1, 2, 3, 4, 5, 6},
					Recurrence: db.RecurrenceTypeWeekly,
					LiveAt:     liveAt,
					ExpireAt:   expireAt,
				}

				store.EXPECT().GetAppointment(gomock.Any(), apt.ID).
					Return(apt, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)

				return &timesensev1.GetAppointmentSlotsRequest{
					Id:       apt.ID,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(72 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetAppointmentSlotsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.GreaterOrEqual(t, len(res.Data.Data), 1)
			},
		},
		{
			name: "success_with_request_range_smaller_than_appointment",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.GetAppointmentSlotsRequest {
				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour) // 30 days

				cal := db.Calendar{
					ID:           id,
					OwnerID:      utils.RandomInt(1, 100),
					Title:        "Test Calendar",
					SlotDuration: 60,
					StartTime:    540,
					StopTime:     600,
					WeekDays:     []int32{0, 1, 2, 3, 4, 5, 6},
					LiveAt:       liveAt,
					ExpireAt:     expireAt,
				}

				apt := db.Appointment{
					ID:         id,
					CalendarID: cal.ID,
					BookerID:   utils.RandomInt(1, 100),
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       []int32{0, 1, 2, 3, 4, 5, 6},
					Recurrence: db.RecurrenceTypeWeekly,
					LiveAt:     liveAt,
					ExpireAt:   expireAt,
				}

				store.EXPECT().GetAppointment(gomock.Any(), apt.ID).
					Return(apt, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)

				// Request only 2 days
				return &timesensev1.GetAppointmentSlotsRequest{
					Id:       apt.ID,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(72 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetAppointmentSlotsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "appointment_not_found",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.GetAppointmentSlotsRequest {
				now := time.Now()

				store.EXPECT().GetAppointment(gomock.Any(), id).
					Return(db.Appointment{}, sql.ErrNoRows)

				return &timesensev1.GetAppointmentSlotsRequest{
					Id:       id,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(48 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetAppointmentSlotsResponse, err error) {
				require.Error(t, err)
				require.Equal(t, ErrAppointmentDoesNotExist, err)
			},
		},
		{
			name: "calendar_not_found",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.GetAppointmentSlotsRequest {
				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(72 * time.Hour)

				apt := db.Appointment{
					ID:         id,
					CalendarID: 999,
					BookerID:   utils.RandomInt(1, 100),
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       []int32{0, 1, 2, 3, 4, 5, 6},
					Recurrence: db.RecurrenceTypeWeekly,
					LiveAt:     liveAt,
					ExpireAt:   expireAt,
				}

				store.EXPECT().GetAppointment(gomock.Any(), apt.ID).
					Return(apt, nil)
				store.EXPECT().GetCalendar(gomock.Any(), apt.CalendarID).
					Return(db.Calendar{}, sql.ErrNoRows)

				return &timesensev1.GetAppointmentSlotsRequest{
					Id:       apt.ID,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(72 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetAppointmentSlotsResponse, err error) {
				require.Error(t, err)
				require.Equal(t, calendars.ErrCalendarDoesNotExist, err)
			},
		},
		{
			name: "internal_error_get_appointment",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.GetAppointmentSlotsRequest {
				now := time.Now()

				store.EXPECT().GetAppointment(gomock.Any(), id).
					Return(db.Appointment{}, sql.ErrConnDone)

				return &timesensev1.GetAppointmentSlotsRequest{
					Id:       id,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(48 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetAppointmentSlotsResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "internal_error_get_calendar",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.GetAppointmentSlotsRequest {
				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(72 * time.Hour)

				apt := db.Appointment{
					ID:         id,
					CalendarID: 999,
					BookerID:   utils.RandomInt(1, 100),
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       []int32{0, 1, 2, 3, 4, 5, 6},
					Recurrence: db.RecurrenceTypeWeekly,
					LiveAt:     liveAt,
					ExpireAt:   expireAt,
				}

				store.EXPECT().GetAppointment(gomock.Any(), apt.ID).
					Return(apt, nil)
				store.EXPECT().GetCalendar(gomock.Any(), apt.CalendarID).
					Return(db.Calendar{}, sql.ErrConnDone)

				return &timesensev1.GetAppointmentSlotsRequest{
					Id:       apt.ID,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(72 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetAppointmentSlotsResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "empty_slots_when_range_invalid",
			builder: func(store *mockdb.MockStore, id int64) *timesensev1.GetAppointmentSlotsRequest {
				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(48 * time.Hour)

				cal := db.Calendar{
					ID:           id,
					OwnerID:      utils.RandomInt(1, 100),
					Title:        "Test Calendar",
					SlotDuration: 60,
					StartTime:    540,
					StopTime:     600,
					WeekDays:     []int32{0, 1, 2, 3, 4, 5, 6},
					LiveAt:       liveAt,
					ExpireAt:     expireAt,
				}

				apt := db.Appointment{
					ID:         id,
					CalendarID: cal.ID,
					BookerID:   utils.RandomInt(1, 100),
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       []int32{0, 1, 2, 3, 4, 5, 6},
					Recurrence: db.RecurrenceTypeWeekly,
					LiveAt:     liveAt,
					ExpireAt:   expireAt,
				}

				store.EXPECT().GetAppointment(gomock.Any(), apt.ID).
					Return(apt, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)

				// Request with expireAt before liveAt (invalid range)
				return &timesensev1.GetAppointmentSlotsRequest{
					Id:       apt.ID,
					LiveAt:   timestamppb.New(now.Add(48 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(24 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetAppointmentSlotsResponse, err error) {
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

			// Clear cache for this appointment before test
			cache.Del(context.Background(), "appointments:"+string(rune(id)))

			handler := NewHandler(config, store, cache)
			res, err := handler.GetAppointmentSlotsService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}