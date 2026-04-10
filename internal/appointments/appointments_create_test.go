package appointments

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	mockdb "github.com/MaraSystems/timesense/db/mock"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/interceptors"
	"github.com/MaraSystems/timesense/internal/calendars"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	"github.com/golang/mock/gomock"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func newTestCalendar(id int64) db.Calendar {
	now := time.Now()
	liveAt := now.Add(24 * time.Hour)
	expireAt := now.Add(30 * 24 * time.Hour)

	return db.Calendar{
		ID:           id,
		OwnerID:      1,
		Title:        "Test Calendar",
		SlotDuration: 30,
		LiveAt:       liveAt,
		ExpireAt:     expireAt,
		StartTime:    540,  // 9:00 AM in minutes
		StopTime:     1020, // 5:00 PM in minutes
		WeekDays:     []int32{1, 2, 3, 4, 5},
		CreatedAt:    sql.NullTime{Time: now, Valid: true},
		UpdatedAt:    sql.NullTime{Time: now, Valid: true},
	}
}

func testUserAppointment() db.User {
	return db.User{
		ID:    1,
		Email: "test@example.com",
	}
}

func authContextAppointment(ctx context.Context, user db.User) context.Context {
	payload := &utils.TokenPayload{
		ID:    uuid.New(),
		Email: user.Email,
	}
	return context.WithValue(ctx, interceptors.AuthKey, payload)
}

func TestCreateAppointment(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest)
		checker func(res *timesensev1.CreateAppointmentResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				cal := newTestCalendar(1)
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(7 * 24 * time.Hour)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, nil)
				store.EXPECT().CreateAppointment(gomock.Any(), gomock.Any()).
					Return(db.Appointment{
						ID:         1,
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
					}, nil)

				return authContextAppointment(context.Background(), user), &timesensev1.CreateAppointmentRequest{
					CalendarId: cal.ID,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       &timesensev1.Days{Values: []int32{6}},
					Months:     &timesensev1.Months{Values: []int32{}},
					Recurrence: timesensev1.Recurrence_RECURRENCE_WEEKLY,
					LiveAt:     timestamppb.New(liveAt),
					ExpireAt:   timestamppb.New(expireAt),
				}
			},
			checker: func(res *timesensev1.CreateAppointmentResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Appointment created successfully", res.Message)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "calendar_not_found",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				calendarId := int64(2)
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(7 * 24 * time.Hour)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), calendarId).
					Return(db.Calendar{}, sql.ErrNoRows)

				return authContextAppointment(context.Background(), user), &timesensev1.CreateAppointmentRequest{
					CalendarId: calendarId,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       &timesensev1.Days{Values: []int32{1, 2, 3, 4, 5}},
					Months:     &timesensev1.Months{Values: []int32{}},
					Recurrence: timesensev1.Recurrence_RECURRENCE_WEEKLY,
					LiveAt:     timestamppb.New(liveAt),
					ExpireAt:   timestamppb.New(expireAt),
				}
			},
			checker: func(res *timesensev1.CreateAppointmentResponse, err error) {
				require.Error(t, err)
				require.Equal(t, calendars.ErrCalendarDoesNotExist, err)
			},
		},
		{
			name: "internal_error_get_calendar",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				calendarId := int64(3)
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(7 * 24 * time.Hour)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), calendarId).
					Return(db.Calendar{}, sql.ErrConnDone)

				return authContextAppointment(context.Background(), user), &timesensev1.CreateAppointmentRequest{
					CalendarId: calendarId,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       &timesensev1.Days{Values: []int32{1, 2, 3, 4, 5}},
					Months:     &timesensev1.Months{Values: []int32{}},
					Recurrence: timesensev1.Recurrence_RECURRENCE_WEEKLY,
					LiveAt:     timestamppb.New(liveAt),
					ExpireAt:   timestamppb.New(expireAt),
				}
			},
			checker: func(res *timesensev1.CreateAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "internal_error_list_appointments",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				cal := newTestCalendar(4)
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(7 * 24 * time.Hour)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, sql.ErrConnDone)

				return authContextAppointment(context.Background(), user), &timesensev1.CreateAppointmentRequest{
					CalendarId: cal.ID,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       &timesensev1.Days{Values: []int32{1, 2, 3, 4, 5}},
					Months:     &timesensev1.Months{Values: []int32{}},
					Recurrence: timesensev1.Recurrence_RECURRENCE_WEEKLY,
					LiveAt:     timestamppb.New(liveAt),
					ExpireAt:   timestamppb.New(expireAt),
				}
			},
			checker: func(res *timesensev1.CreateAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "failed to fetch calendar appointments"))
			},
		},
		{
			name: "internal_error_create_appointment",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				cal := newTestCalendar(5)
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(7 * 24 * time.Hour)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, nil)
				store.EXPECT().CreateAppointment(gomock.Any(), gomock.Any()).
					Return(db.Appointment{}, sql.ErrConnDone)

				return authContextAppointment(context.Background(), user), &timesensev1.CreateAppointmentRequest{
					CalendarId: cal.ID,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       &timesensev1.Days{Values: []int32{6}},
					Months:     &timesensev1.Months{Values: []int32{}},
					Recurrence: timesensev1.Recurrence_RECURRENCE_WEEKLY,
					LiveAt:     timestamppb.New(liveAt),
					ExpireAt:   timestamppb.New(expireAt),
				}
			},
			checker: func(res *timesensev1.CreateAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "appointment_date_before_calendar_live_at",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				cal := newTestCalendar(6)
				cache.FlushAll(context.Background())

				now := time.Now()
				appointmentLiveAt := now.Add(12 * time.Hour)
				appointmentExpireAt := now.Add(48 * time.Hour)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)

				return authContextAppointment(context.Background(), user), &timesensev1.CreateAppointmentRequest{
					CalendarId: cal.ID,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       &timesensev1.Days{Values: []int32{6}},
					Months:     &timesensev1.Months{Values: []int32{}},
					Recurrence: timesensev1.Recurrence_RECURRENCE_WEEKLY,
					LiveAt:     timestamppb.New(appointmentLiveAt),
					ExpireAt:   timestamppb.New(appointmentExpireAt),
				}
			},
			checker: func(res *timesensev1.CreateAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "appointment is not within calendar date range"))
			},
		},
		{
			name: "appointment_date_after_calendar_expire_at",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				cal := newTestCalendar(7)
				cache.FlushAll(context.Background())

				now := time.Now()
				appointmentLiveAt := now.Add(24 * time.Hour)
				appointmentExpireAt := now.Add(60 * 24 * time.Hour)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)

				return authContextAppointment(context.Background(), user), &timesensev1.CreateAppointmentRequest{
					CalendarId: cal.ID,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       &timesensev1.Days{Values: []int32{6}},
					Months:     &timesensev1.Months{Values: []int32{}},
					Recurrence: timesensev1.Recurrence_RECURRENCE_WEEKLY,
					LiveAt:     timestamppb.New(appointmentLiveAt),
					ExpireAt:   timestamppb.New(appointmentExpireAt),
				}
			},
			checker: func(res *timesensev1.CreateAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "appointment is not within calendar date range"))
			},
		},
		{
			name: "appointment_time_before_calendar_start_time",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				cal := newTestCalendar(8)
				cache.FlushAll(context.Background())

				now := time.Now()
				appointmentLiveAt := now.Add(24 * time.Hour)
				appointmentExpireAt := now.Add(7 * 24 * time.Hour)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)

				return authContextAppointment(context.Background(), user), &timesensev1.CreateAppointmentRequest{
					CalendarId: cal.ID,
					Title:      "Test Appointment",
					StartTime:  480, // 8:00 AM - before calendar's 9:00 AM start
					StopTime:   540,
					Days:       &timesensev1.Days{Values: []int32{6}},
					Months:     &timesensev1.Months{Values: []int32{}},
					Recurrence: timesensev1.Recurrence_RECURRENCE_WEEKLY,
					LiveAt:     timestamppb.New(appointmentLiveAt),
					ExpireAt:   timestamppb.New(appointmentExpireAt),
				}
			},
			checker: func(res *timesensev1.CreateAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "appointment is not within calendar time range"))
			},
		},
		{
			name: "appointment_time_after_calendar_stop_time",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				cal := newTestCalendar(9)
				cache.FlushAll(context.Background())

				now := time.Now()
				appointmentLiveAt := now.Add(24 * time.Hour)
				appointmentExpireAt := now.Add(7 * 24 * time.Hour)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)

				return authContextAppointment(context.Background(), user), &timesensev1.CreateAppointmentRequest{
					CalendarId: cal.ID,
					Title:      "Test Appointment",
					StartTime:  1020,
					StopTime:   1080,
					Days:       &timesensev1.Days{Values: []int32{6}},
					Months:     &timesensev1.Months{Values: []int32{}},
					Recurrence: timesensev1.Recurrence_RECURRENCE_WEEKLY,
					LiveAt:     timestamppb.New(appointmentLiveAt),
					ExpireAt:   timestamppb.New(appointmentExpireAt),
				}
			},
			checker: func(res *timesensev1.CreateAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "appointment is not within calendar time range"))
			},
		},
		{
			name: "invalid_weekly_days_more_than_7",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(7 * 24 * time.Hour)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)

				return authContextAppointment(context.Background(), user), &timesensev1.CreateAppointmentRequest{
					CalendarId: 1,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       &timesensev1.Days{Values: []int32{0, 1, 2, 3, 4, 5, 6, 0}},
					Months:     &timesensev1.Months{Values: []int32{}},
					Recurrence: timesensev1.Recurrence_RECURRENCE_WEEKLY,
					LiveAt:     timestamppb.New(liveAt),
					ExpireAt:   timestamppb.New(expireAt),
				}
			},
			checker: func(res *timesensev1.CreateAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "invalid weekly appointment days"))
				require.True(t, strings.Contains(err.Error(), "expects at most 7days"))
			},
		},
		{
			name: "invalid_weekly_days_value_greater_than_6",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(7 * 24 * time.Hour)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)

				return authContextAppointment(context.Background(), user), &timesensev1.CreateAppointmentRequest{
					CalendarId: 1,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       &timesensev1.Days{Values: []int32{7}},
					Months:     &timesensev1.Months{Values: []int32{}},
					Recurrence: timesensev1.Recurrence_RECURRENCE_WEEKLY,
					LiveAt:     timestamppb.New(liveAt),
					ExpireAt:   timestamppb.New(expireAt),
				}
			},
			checker: func(res *timesensev1.CreateAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "invalid weekly appointment days"))
				require.True(t, strings.Contains(err.Error(), "must range from 0 to 6"))
			},
		},
		{
			name: "unauthorized_no_token",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(7 * 24 * time.Hour)

				return context.Background(), &timesensev1.CreateAppointmentRequest{
					CalendarId: 1,
					Title:      "Test Appointment",
					StartTime:  540,
					StopTime:   600,
					Days:       &timesensev1.Days{Values: []int32{6}},
					Months:     &timesensev1.Months{Values: []int32{}},
					Recurrence: timesensev1.Recurrence_RECURRENCE_WEEKLY,
					LiveAt:     timestamppb.New(liveAt),
					ExpireAt:   timestamppb.New(expireAt),
				}
			},
			checker: func(res *timesensev1.CreateAppointmentResponse, err error) {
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
			res, err := handler.CreateAppointmentService(ctx, req)
			tc.checker(res, err)
		})
	}
}