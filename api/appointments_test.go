package api

import (
	"context"
	"database/sql"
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

func newTestAppointmentAPI(now time.Time, calendarID, bookerID int64) db.Appointment {
	liveAt := now.Add(24 * time.Hour)
	expireAt := now.Add(30 * 24 * time.Hour)

	return db.Appointment{
		ID:         utils.RandomInt(1, 1000),
		CalendarID: calendarID,
		BookerID:   bookerID,
		Title:      "Test Appointment",
		StartTime:  540,
		StopTime:   600,
		Days:       []int32{6}, // Saturday - not in calendar's weekdays
		Recurrence: db.RecurrenceTypeWeekly,
		LiveAt:     liveAt,
		ExpireAt:   expireAt,
		CreatedAt:  sql.NullTime{Time: now, Valid: true},
		UpdatedAt:  sql.NullTime{Time: now, Valid: true},
	}
}

func newTestCalendarAPI(now time.Time, ownerID int64) db.Calendar {
	return db.Calendar{
		ID:           utils.RandomInt(1, 100),
		OwnerID:      ownerID,
		Title:        "Test Calendar",
		SlotDuration: 30,
		LiveAt:       now.Add(24 * time.Hour),
		ExpireAt:     now.Add(30 * 24 * time.Hour),
		StartTime:    540,
		StopTime:     1020,
		WeekDays:     []int32{1, 2, 3, 4, 5}, // Mon-Fri
		CreatedAt:    sql.NullTime{Time: now, Valid: true},
		UpdatedAt:    sql.NullTime{Time: now, Valid: true},
	}
}

// ============== CreateAppointment ==============

func TestCreateAppointmentAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest)
		checker func(res *timesensev1.CreateAppointmentResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				now := time.Now()
				cal := newTestCalendarAPI(now, user.ID)
				apt := newTestAppointmentAPI(now, cal.ID, user.ID)

				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(7 * 24 * time.Hour)

				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, nil)
				store.EXPECT().ExecuteTx(gomock.Any(), gomock.Any()).
					Return(apt, nil)

				return authContextAPI(context.Background(), user), &timesensev1.CreateAppointmentRequest{
					CalendarId: cal.ID,
					Title:      apt.Title,
					StartTime:  apt.StartTime,
					StopTime:   apt.StopTime,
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
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				calendarId := utils.RandomInt(1, 100)
				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(7 * 24 * time.Hour)

				store.EXPECT().GetCalendar(gomock.Any(), calendarId).
					Return(db.Calendar{}, sql.ErrNoRows)

				return authContextAPI(context.Background(), user), &timesensev1.CreateAppointmentRequest{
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
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
				now := time.Now()
				cal := newTestCalendarAPI(now, user.ID)
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(7 * 24 * time.Hour)

				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, nil)
				store.EXPECT().ExecuteTx(gomock.Any(), gomock.Any()).
					Return(db.Appointment{}, sql.ErrConnDone)

				return authContextAPI(context.Background(), user), &timesensev1.CreateAppointmentRequest{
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
			},
		},
		{
			name: "unauthorized_no_token",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateAppointmentRequest) {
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
				require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			user := testUserAPI()
			ctx, req := tc.builder(store, user)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})
			cache.FlushAll(context.Background()).Result()

			server, err := TestServer(store, cache)
			require.NoError(t, err)

			res, err := server.CreateAppointment(ctx, req)
			tc.checker(res, err)
		})
	}
}

// ============== GetAppointment ==============

func TestGetAppointmentAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *timesensev1.GetAppointmentRequest
		checker func(res *timesensev1.GetAppointmentResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *timesensev1.GetAppointmentRequest {
				now := time.Now()
				apt := newTestAppointmentAPI(now, 1, 1)
				store.EXPECT().GetAppointment(gomock.Any(), apt.ID).
					Return(apt, nil)
				return &timesensev1.GetAppointmentRequest{Id: apt.ID}
			},
			checker: func(res *timesensev1.GetAppointmentResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Appointment retrieved successfully", res.Message)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "not_found",
			builder: func(store *mockdb.MockStore) *timesensev1.GetAppointmentRequest {
				id := utils.RandomInt(1, 1000)
				store.EXPECT().GetAppointment(gomock.Any(), id).
					Return(db.Appointment{}, sql.ErrNoRows)
				return &timesensev1.GetAppointmentRequest{Id: id}
			},
			checker: func(res *timesensev1.GetAppointmentResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *timesensev1.GetAppointmentRequest {
				id := utils.RandomInt(1, 1000)
				store.EXPECT().GetAppointment(gomock.Any(), id).
					Return(db.Appointment{}, sql.ErrConnDone)
				return &timesensev1.GetAppointmentRequest{Id: id}
			},
			checker: func(res *timesensev1.GetAppointmentResponse, err error) {
				require.Error(t, err)
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			req := tc.builder(store)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})

			server, err := TestServer(store, cache)
			require.NoError(t, err)

			res, err := server.GetAppointment(context.Background(), req)
			tc.checker(res, err)
		})
	}
}

// ============== ListAppointments ==============

func TestListAppointmentsAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *timesensev1.ListAppointmentsRequest
		checker func(res *timesensev1.ListAppointmentsResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *timesensev1.ListAppointmentsRequest {
				now := time.Now()
				appointments := []db.Appointment{
					newTestAppointmentAPI(now, 1, 1),
					newTestAppointmentAPI(now, 1, 1),
				}
				calendarID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)
				expireAt := now.Add(24 * time.Hour)

				store.EXPECT().ListAppointments(gomock.Any(), gomock.Any()).Return(appointments, nil)

				return &timesensev1.ListAppointmentsRequest{
					CalendarId: &calendarID,
					Limit:      limit,
					Offset:     offset,
					LiveAt:     timestamppb.New(now),
					ExpireAt:   timestamppb.New(expireAt),
				}
			},
			checker: func(res *timesensev1.ListAppointmentsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Len(t, res.Data, 2)
			},
		},
		{
			name: "empty_list",
			builder: func(store *mockdb.MockStore) *timesensev1.ListAppointmentsRequest {
				calendarID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)
				now := time.Now()
				expireAt := now.Add(24 * time.Hour)

				store.EXPECT().ListAppointments(gomock.Any(), gomock.Any()).
					Return([]db.Appointment{}, nil)

				return &timesensev1.ListAppointmentsRequest{
					CalendarId: &calendarID,
					Limit:      limit,
					Offset:     offset,
					LiveAt:     timestamppb.New(now),
					ExpireAt:   timestamppb.New(expireAt),
				}
			},
			checker: func(res *timesensev1.ListAppointmentsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Empty(t, res.Data)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *timesensev1.ListAppointmentsRequest {
				calendarID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)
				now := time.Now()
				expireAt := now.Add(24 * time.Hour)

				store.EXPECT().ListAppointments(gomock.Any(), gomock.Any()).
					Return(nil, sql.ErrConnDone)

				return &timesensev1.ListAppointmentsRequest{
					CalendarId: &calendarID,
					Limit:      limit,
					Offset:     offset,
					LiveAt:     timestamppb.New(now),
					ExpireAt:   timestamppb.New(expireAt),
				}
			},
			checker: func(res *timesensev1.ListAppointmentsResponse, err error) {
				require.Error(t, err)
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			req := tc.builder(store)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})

			server, err := TestServer(store, cache)
			require.NoError(t, err)

			res, err := server.ListAppointments(context.Background(), req)
			tc.checker(res, err)
		})
	}
}

// ============== UpdateAppointment ==============

func TestUpdateAppointmentAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest)
		checker func(res *timesensev1.UpdateAppointmentResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				now := time.Now()
				cal := newTestCalendarAPI(now, user.ID)
				apt := newTestAppointmentAPI(now, cal.ID, user.ID)

				updatedApt := apt
				updatedApt.Title = "Updated Title"

				store.EXPECT().GetAppointment(gomock.Any(), apt.ID).
					Return(apt, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, nil)
				store.EXPECT().ExecuteTx(gomock.Any(), gomock.Any()).
					Return(updatedApt, nil)

				title := "Updated Title"
				return authContextAPI(context.Background(), user), &timesensev1.UpdateAppointmentRequest{
					Id:    apt.ID,
					Title: &title,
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
			name: "not_found",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				id := utils.RandomInt(1, 1000)

				store.EXPECT().GetAppointment(gomock.Any(), id).
					Return(db.Appointment{}, sql.ErrNoRows)

				title := "Updated Title"
				return authContextAPI(context.Background(), user), &timesensev1.UpdateAppointmentRequest{
					Id:    id,
					Title: &title,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				now := time.Now()
				cal := newTestCalendarAPI(now, user.ID)
				apt := newTestAppointmentAPI(now, cal.ID, user.ID)

				store.EXPECT().GetAppointment(gomock.Any(), apt.ID).
					Return(apt, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, nil)
				store.EXPECT().ExecuteTx(gomock.Any(), gomock.Any()).
					Return(db.Appointment{}, sql.ErrConnDone)

				title := "Updated Title"
				return authContextAPI(context.Background(), user), &timesensev1.UpdateAppointmentRequest{
					Id:    apt.ID,
					Title: &title,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "unauthorized_no_token",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				now := time.Now()
				apt := newTestAppointmentAPI(now, 1, 1)
				title := "Updated Title"
				return context.Background(), &timesensev1.UpdateAppointmentRequest{
					Id:    apt.ID,
					Title: &title,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
				require.Error(t, err)
				require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
			},
		},
		{
			name: "permission_denied_not_owner",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.UpdateAppointmentRequest) {
				now := time.Now()
				apt := newTestAppointmentAPI(now, 1, 999) // Different booker

				store.EXPECT().GetAppointment(gomock.Any(), apt.ID).
					Return(apt, nil)

				title := "Updated Title"
				return authContextAPI(context.Background(), user), &timesensev1.UpdateAppointmentRequest{
					Id:    apt.ID,
					Title: &title,
				}
			},
			checker: func(res *timesensev1.UpdateAppointmentResponse, err error) {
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
			user := testUserAPI()
			ctx, req := tc.builder(store, user)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})
			cache.FlushAll(context.Background()).Result()

			server, err := TestServer(store, cache)
			require.NoError(t, err)

			res, err := server.UpdateAppointment(ctx, req)
			tc.checker(res, err)
		})
	}
}

// ============== DeleteAppointment ==============

func TestDeleteAppointmentAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.DeleteAppointmentRequest)
		checker func(res *timesensev1.DeleteAppointmentResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.DeleteAppointmentRequest) {
				now := time.Now()
				apt := newTestAppointmentAPI(now, 1, user.ID)

				store.EXPECT().GetAppointment(gomock.Any(), apt.ID).
					Return(apt, nil)
				store.EXPECT().DeleteAppointment(gomock.Any(), apt.ID).
					Return(nil)

				return authContextAPI(context.Background(), user), &timesensev1.DeleteAppointmentRequest{Id: apt.ID}
			},
			checker: func(res *timesensev1.DeleteAppointmentResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Appointment deleted successfully", res.Message)
			},
		},
		{
			name: "not_found",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.DeleteAppointmentRequest) {
				id := utils.RandomInt(1, 1000)

				store.EXPECT().GetAppointment(gomock.Any(), id).
					Return(db.Appointment{}, sql.ErrNoRows)

				return authContextAPI(context.Background(), user), &timesensev1.DeleteAppointmentRequest{Id: id}
			},
			checker: func(res *timesensev1.DeleteAppointmentResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.DeleteAppointmentRequest) {
				now := time.Now()
				apt := newTestAppointmentAPI(now, 1, user.ID)

				store.EXPECT().GetAppointment(gomock.Any(), apt.ID).
					Return(apt, nil)
				store.EXPECT().DeleteAppointment(gomock.Any(), apt.ID).
					Return(sql.ErrConnDone)

				return authContextAPI(context.Background(), user), &timesensev1.DeleteAppointmentRequest{Id: apt.ID}
			},
			checker: func(res *timesensev1.DeleteAppointmentResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "unauthorized_no_token",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.DeleteAppointmentRequest) {
				now := time.Now()
				apt := newTestAppointmentAPI(now, 1, 1)
				return context.Background(), &timesensev1.DeleteAppointmentRequest{Id: apt.ID}
			},
			checker: func(res *timesensev1.DeleteAppointmentResponse, err error) {
				require.Error(t, err)
				require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
			},
		},
		{
			name: "permission_denied_not_owner",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.DeleteAppointmentRequest) {
				now := time.Now()
				apt := newTestAppointmentAPI(now, 1, 999) // Different booker

				store.EXPECT().GetAppointment(gomock.Any(), apt.ID).
					Return(apt, nil)

				return authContextAPI(context.Background(), user), &timesensev1.DeleteAppointmentRequest{Id: apt.ID}
			},
			checker: func(res *timesensev1.DeleteAppointmentResponse, err error) {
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
			user := testUserAPI()
			ctx, req := tc.builder(store, user)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})
			cache.FlushAll(context.Background()).Result()

			server, err := TestServer(store, cache)
			require.NoError(t, err)

			res, err := server.DeleteAppointment(ctx, req)
			tc.checker(res, err)
		})
	}
}

// ============== GetAppointmentSlots ==============

func TestGetAppointmentSlotsAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *timesensev1.GetAppointmentSlotsRequest
		checker func(res *timesensev1.GetAppointmentSlotsResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *timesensev1.GetAppointmentSlotsRequest {
				now := time.Now()
				id := utils.RandomInt(1, 1000)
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
			},
		},
		{
			name: "appointment_not_found",
			builder: func(store *mockdb.MockStore) *timesensev1.GetAppointmentSlotsRequest {
				now := time.Now()
				id := utils.RandomInt(1, 1000)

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
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *timesensev1.GetAppointmentSlotsRequest {
				now := time.Now()
				id := utils.RandomInt(1, 1000)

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
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			req := tc.builder(store)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})

			server, err := TestServer(store, cache)
			require.NoError(t, err)

			res, err := server.GetAppointmentSlots(context.Background(), req)
			tc.checker(res, err)
		})
	}
}
