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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestUpdateAppointment(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest)
		checker func(res *timesensev1.UpdateAppointmentResponse, err error)
	}{
		{
			name: "success_update_title",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				cal := db.Calendar{
					ID:           1,
					OwnerID:      1,
					Title:        "Test Calendar",
					SlotDuration: 30,
					LiveAt:       liveAt,
					ExpireAt:     expireAt,
					StartTime:    540,
					StopTime:     1020,
					WeekDays:     []int32{1, 2, 3, 4, 5},
					CreatedAt:    sql.NullTime{Time: now, Valid: true},
					UpdatedAt:    sql.NullTime{Time: now, Valid: true},
				}

				appointment := db.Appointment{
					ID:         1,
					CalendarID: cal.ID,
					BookerID:   user.ID,
					Title:      "Old Title",
					StartTime:  540,
					StopTime:   600,
					Days:       []int32{6},
					Recurrence: db.RecurrenceTypeWeekly,
					LiveAt:     liveAt,
					ExpireAt:   expireAt,
					CreatedAt:  sql.NullTime{Time: now, Valid: true},
					UpdatedAt:  sql.NullTime{Time: now, Valid: true},
				}

				newTitle := "Updated Title"

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetAppointment(gomock.Any(), appointment.ID).
					Return(appointment, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, nil)
				store.EXPECT().UpdateAppointment(gomock.Any(), gomock.Any()).
					Return(db.Appointment{
						ID:         appointment.ID,
						CalendarID: appointment.CalendarID,
						BookerID:   appointment.BookerID,
						Title:      newTitle,
						StartTime:  appointment.StartTime,
						StopTime:   appointment.StopTime,
						Days:       appointment.Days,
						Recurrence: appointment.Recurrence,
						LiveAt:     appointment.LiveAt,
						ExpireAt:   appointment.ExpireAt,
						CreatedAt:  appointment.CreatedAt,
						UpdatedAt:  sql.NullTime{Time: now, Valid: true},
					}, nil)

				return authContextAppointment(context.Background(), user), &timesensev1.UpdateAppointmentRequest{
					Id:       appointment.ID,
					Title:    &newTitle,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Appointment updated successfully", res.Message)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "success_update_time",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				cal := db.Calendar{
					ID:           2,
					OwnerID:      1,
					Title:        "Test Calendar",
					SlotDuration: 30,
					LiveAt:       liveAt,
					ExpireAt:     expireAt,
					StartTime:    540,
					StopTime:     1020,
					WeekDays:     []int32{1, 2, 3, 4, 5},
					CreatedAt:    sql.NullTime{Time: now, Valid: true},
					UpdatedAt:    sql.NullTime{Time: now, Valid: true},
				}

				appointment := db.Appointment{
					ID:         2,
					CalendarID: cal.ID,
					BookerID:   user.ID,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       []int32{6},
					Recurrence: db.RecurrenceTypeWeekly,
					LiveAt:     liveAt,
					ExpireAt:   expireAt,
					CreatedAt:  sql.NullTime{Time: now, Valid: true},
					UpdatedAt:  sql.NullTime{Time: now, Valid: true},
				}

				newStartTime := int32(600)
				newStopTime := int32(660)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetAppointment(gomock.Any(), appointment.ID).
					Return(appointment, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, nil)
				store.EXPECT().UpdateAppointment(gomock.Any(), gomock.Any()).
					Return(db.Appointment{
						ID:         appointment.ID,
						CalendarID: appointment.CalendarID,
						BookerID:   appointment.BookerID,
						Title:      appointment.Title,
						StartTime:  newStartTime,
						StopTime:   newStopTime,
						Days:       appointment.Days,
						Recurrence: appointment.Recurrence,
						LiveAt:     appointment.LiveAt,
						ExpireAt:   appointment.ExpireAt,
						CreatedAt:  appointment.CreatedAt,
						UpdatedAt:  sql.NullTime{Time: now, Valid: true},
					}, nil)

				return authContextAppointment(context.Background(), user), &timesensev1.UpdateAppointmentRequest{
					Id:        appointment.ID,
					StartTime: &newStartTime,
					StopTime:  &newStopTime,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "appointment_not_found",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				cache.FlushAll(context.Background())

				appointmentId := int64(999)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetAppointment(gomock.Any(), appointmentId).
					Return(db.Appointment{}, sql.ErrNoRows)

				newTitle := "Updated Title"
				return authContextAppointment(context.Background(), user), &timesensev1.UpdateAppointmentRequest{
					Id:    appointmentId,
					Title: &newTitle,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
				require.Error(t, err)
				require.Equal(t, ErrAppointmentDoesNotExist, err)
			},
		},
		{
			name: "permission_denied_wrong_booker",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				appointment := db.Appointment{
					ID:         3,
					CalendarID: 1,
					BookerID:   999, // Different booker
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       []int32{6},
					Recurrence: db.RecurrenceTypeWeekly,
					LiveAt:     liveAt,
					ExpireAt:   expireAt,
					CreatedAt:  sql.NullTime{Time: now, Valid: true},
					UpdatedAt:  sql.NullTime{Time: now, Valid: true},
				}

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetAppointment(gomock.Any(), appointment.ID).
					Return(appointment, nil)

				newTitle := "Updated Title"
				return authContextAppointment(context.Background(), user), &timesensev1.UpdateAppointmentRequest{
					Id:    appointment.ID,
					Title: &newTitle,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, codes.PermissionDenied, st.Code())
			},
		},
		{
			name: "invalid_weekly_days_more_than_7",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				cal := db.Calendar{
					ID:           4,
					OwnerID:      1,
					Title:        "Test Calendar",
					SlotDuration: 30,
					LiveAt:       liveAt,
					ExpireAt:     expireAt,
					StartTime:    540,
					StopTime:     1020,
					WeekDays:     []int32{1, 2, 3, 4, 5},
					CreatedAt:    sql.NullTime{Time: now, Valid: true},
					UpdatedAt:    sql.NullTime{Time: now, Valid: true},
				}

				appointment := db.Appointment{
					ID:         4,
					CalendarID: cal.ID,
					BookerID:   user.ID,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       []int32{6},
					Recurrence: db.RecurrenceTypeWeekly,
					LiveAt:     liveAt,
					ExpireAt:   expireAt,
					CreatedAt:  sql.NullTime{Time: now, Valid: true},
					UpdatedAt:  sql.NullTime{Time: now, Valid: true},
				}

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetAppointment(gomock.Any(), appointment.ID).
					Return(appointment, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)

				recurrence := timesensev1.Recurrence_RECURRENCE_WEEKLY

				return authContextAppointment(context.Background(), user), &timesensev1.UpdateAppointmentRequest{
					Id:         appointment.ID,
					Days:       &timesensev1.Days{Values: []int32{0, 1, 2, 3, 4, 5, 6, 0}},
					Recurrence: &recurrence,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "invalid weekly appointment days"))
				require.True(t, strings.Contains(err.Error(), "expects at most 7days"))
			},
		},
		{
			name: "invalid_weekly_days_value_greater_than_6",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				cal := db.Calendar{
					ID:           5,
					OwnerID:      1,
					Title:        "Test Calendar",
					SlotDuration: 30,
					LiveAt:       liveAt,
					ExpireAt:     expireAt,
					StartTime:    540,
					StopTime:     1020,
					WeekDays:     []int32{1, 2, 3, 4, 5},
					CreatedAt:    sql.NullTime{Time: now, Valid: true},
					UpdatedAt:    sql.NullTime{Time: now, Valid: true},
				}

				appointment := db.Appointment{
					ID:         5,
					CalendarID: cal.ID,
					BookerID:   user.ID,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       []int32{6},
					Recurrence: db.RecurrenceTypeWeekly,
					LiveAt:     liveAt,
					ExpireAt:   expireAt,
					CreatedAt:  sql.NullTime{Time: now, Valid: true},
					UpdatedAt:  sql.NullTime{Time: now, Valid: true},
				}

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetAppointment(gomock.Any(), appointment.ID).
					Return(appointment, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)

				recurrence := timesensev1.Recurrence_RECURRENCE_WEEKLY

				return authContextAppointment(context.Background(), user), &timesensev1.UpdateAppointmentRequest{
					Id:         appointment.ID,
					Days:       &timesensev1.Days{Values: []int32{7}},
					Recurrence: &recurrence,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "invalid weekly appointment days"))
				require.True(t, strings.Contains(err.Error(), "must range from 0 to 6"))
			},
		},
		{
			name: "calendar_not_found",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				appointment := db.Appointment{
					ID:         6,
					CalendarID: 999,
					BookerID:   user.ID,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       []int32{6},
					Recurrence: db.RecurrenceTypeWeekly,
					LiveAt:     liveAt,
					ExpireAt:   expireAt,
					CreatedAt:  sql.NullTime{Time: now, Valid: true},
					UpdatedAt:  sql.NullTime{Time: now, Valid: true},
				}

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetAppointment(gomock.Any(), appointment.ID).
					Return(appointment, nil)
				store.EXPECT().GetCalendar(gomock.Any(), appointment.CalendarID).
					Return(db.Calendar{}, sql.ErrNoRows)

				newTitle := "Updated Title"
				return authContextAppointment(context.Background(), user), &timesensev1.UpdateAppointmentRequest{
					Id:    appointment.ID,
					Title: &newTitle,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
				require.Error(t, err)
				require.Equal(t, calendars.ErrCalendarDoesNotExist, err)
			},
		},
		{
			name: "appointment_time_outside_calendar_range",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				cal := db.Calendar{
					ID:           7,
					OwnerID:      1,
					Title:        "Test Calendar",
					SlotDuration: 30,
					LiveAt:       liveAt,
					ExpireAt:     expireAt,
					StartTime:    540,
					StopTime:     1020,
					WeekDays:     []int32{1, 2, 3, 4, 5},
					CreatedAt:    sql.NullTime{Time: now, Valid: true},
					UpdatedAt:    sql.NullTime{Time: now, Valid: true},
				}

				appointment := db.Appointment{
					ID:         7,
					CalendarID: cal.ID,
					BookerID:   user.ID,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       []int32{6},
					Recurrence: db.RecurrenceTypeWeekly,
					LiveAt:     liveAt,
					ExpireAt:   expireAt,
					CreatedAt:  sql.NullTime{Time: now, Valid: true},
					UpdatedAt:  sql.NullTime{Time: now, Valid: true},
				}

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetAppointment(gomock.Any(), appointment.ID).
					Return(appointment, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)

				newStartTime := int32(480)
				newStopTime := int32(540)

				return authContextAppointment(context.Background(), user), &timesensev1.UpdateAppointmentRequest{
					Id:        appointment.ID,
					StartTime: &newStartTime,
					StopTime:  &newStopTime,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "appointment is not within calendar time range"))
			},
		},
		{
			name: "internal_error_get_appointment",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				cache.FlushAll(context.Background())

				appointmentId := int64(8)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetAppointment(gomock.Any(), appointmentId).
					Return(db.Appointment{}, sql.ErrConnDone)

				newTitle := "Updated Title"
				return authContextAppointment(context.Background(), user), &timesensev1.UpdateAppointmentRequest{
					Id:    appointmentId,
					Title: &newTitle,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "internal_error_update_appointment",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				cal := db.Calendar{
					ID:           10,
					OwnerID:      1,
					Title:        "Test Calendar",
					SlotDuration: 30,
					LiveAt:       liveAt,
					ExpireAt:     expireAt,
					StartTime:    540,
					StopTime:     1020,
					WeekDays:     []int32{1, 2, 3, 4, 5},
					CreatedAt:    sql.NullTime{Time: now, Valid: true},
					UpdatedAt:    sql.NullTime{Time: now, Valid: true},
				}

				appointment := db.Appointment{
					ID:         10,
					CalendarID: cal.ID,
					BookerID:   user.ID,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       []int32{6},
					Recurrence: db.RecurrenceTypeWeekly,
					LiveAt:     liveAt,
					ExpireAt:   expireAt,
					CreatedAt:  sql.NullTime{Time: now, Valid: true},
					UpdatedAt:  sql.NullTime{Time: now, Valid: true},
				}

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetAppointment(gomock.Any(), appointment.ID).
					Return(appointment, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, nil)
				store.EXPECT().UpdateAppointment(gomock.Any(), gomock.Any()).
					Return(db.Appointment{}, sql.ErrConnDone)

				newTitle := "Updated Title"
				return authContextAppointment(context.Background(), user), &timesensev1.UpdateAppointmentRequest{
					Id:    appointment.ID,
					Title: &newTitle,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "unauthorized_no_token",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				cache.FlushAll(context.Background())

				newTitle := "Updated Title"
				return context.Background(), &timesensev1.UpdateAppointmentRequest{
					Id:    1,
					Title: &newTitle,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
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
			user := testUserAppointment()

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})

			ctx, req := tc.builder(store, cache, user)

			handler := NewHandler(config, store, cache)
			res, err := handler.UpdateAppointmentService(ctx, req)
			tc.checker(res, err)
		})
	}
}