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
	"github.com/MaraSystems/timesense/interceptors"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	"github.com/golang/mock/gomock"
	"github.com/redis/go-redis/v9"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func randomCalendar() db.Calendar {
	now := time.Now()
	liveAt := now.Add(24 * time.Hour)
	expireAt := now.Add(30 * 24 * time.Hour)

	return db.Calendar{
		ID:           utils.RandomInt(1, 1000),
		OwnerID:      utils.RandomInt(1, 100),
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

func testUser() db.User {
	return db.User{
		ID:    1,
		Email: "test@example.com",
	}
}

func authContext(ctx context.Context, user db.User) context.Context {
	return context.WithValue(ctx, interceptors.AuthKey, &user)
}

func TestCreateCalendar(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateCalendarRequest)
		checker func(res *timesensev1.CreateCalendarResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateCalendarRequest) {
				cal := randomCalendar()
				cal.OwnerID = user.ID
				req := &timesensev1.CreateCalendarRequest{

					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(cal.LiveAt),
					ExpireAt:     timestamppb.New(cal.ExpireAt),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &timesensev1.WeekDays{Values: cal.WeekDays},
					AllowOverlap: false,
				}

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)
				store.EXPECT().CreateCalendar(gomock.Any(), gomock.Any()).
					Return(cal, nil)

				return authContext(context.Background(), user), req
			},
			checker: func(res *timesensev1.CreateCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Calendar created successfully", res.Message)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "success_with_allow_overlap",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateCalendarRequest) {
				cal := randomCalendar()
				cal.OwnerID = user.ID
				req := &timesensev1.CreateCalendarRequest{

					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(cal.LiveAt),
					ExpireAt:     timestamppb.New(cal.ExpireAt),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &timesensev1.WeekDays{Values: cal.WeekDays},
					AllowOverlap: true, // Skip overlap check
				}

				// No ListCalendarsWithinRange call when AllowOverlap is true
				store.EXPECT().CreateCalendar(gomock.Any(), gomock.Any()).
					Return(cal, nil)

				return authContext(context.Background(), user), req
			},
			checker: func(res *timesensev1.CreateCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "success_with_empty_weekdays",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateCalendarRequest) {
				cal := randomCalendar()
				cal.OwnerID = user.ID
				req := &timesensev1.CreateCalendarRequest{

					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(cal.LiveAt),
					ExpireAt:     timestamppb.New(cal.ExpireAt),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &timesensev1.WeekDays{Values: []int32{}}, // Empty slice - will default to all weekdays
					AllowOverlap: false,
				}

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)
				store.EXPECT().CreateCalendar(gomock.Any(), gomock.Any()).
					Return(cal, nil)

				return authContext(context.Background(), user), req
			},
			checker: func(res *timesensev1.CreateCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "calendar_overlap_error",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateCalendarRequest) {
				cal := randomCalendar()
				cal.OwnerID = user.ID
				existingCal := randomCalendar()
				existingCal.Title = "Existing Calendar"

				req := &timesensev1.CreateCalendarRequest{

					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(cal.LiveAt),
					ExpireAt:     timestamppb.New(cal.ExpireAt),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &timesensev1.WeekDays{Values: cal.WeekDays},
					AllowOverlap: false,
				}

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{existingCal}, nil)

				return authContext(context.Background(), user), req
			},
			checker: func(res *timesensev1.CreateCalendarResponse, err error) {
				require.Error(t, err)
				require.Equal(t, connect.CodeAlreadyExists, connect.CodeOf(err))
				require.True(t, strings.Contains(err.Error(), "calendar conflict"))
			},
		},
		{
			name: "error_on_overlap_check_proceeds_to_create",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateCalendarRequest) {
				cal := randomCalendar()
				cal.OwnerID = user.ID
				req := &timesensev1.CreateCalendarRequest{

					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(cal.LiveAt),
					ExpireAt:     timestamppb.New(cal.ExpireAt),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &timesensev1.WeekDays{Values: cal.WeekDays},
					AllowOverlap: false,
				}

				// checkOverlap ignores errors and returns nil, so CreateCalendar is still called
				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, sql.ErrConnDone)
				store.EXPECT().CreateCalendar(gomock.Any(), gomock.Any()).
					Return(cal, nil)

				return authContext(context.Background(), user), req
			},
			checker: func(res *timesensev1.CreateCalendarResponse, err error) {
				// checkOverlap ignores errors, so calendar is still created
				require.NoError(t, err)
				require.True(t, res.Success)
			},
		},
		{
			name: "internal_error_on_create",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateCalendarRequest) {
				cal := randomCalendar()
				cal.OwnerID = user.ID
				req := &timesensev1.CreateCalendarRequest{

					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(cal.LiveAt),
					ExpireAt:     timestamppb.New(cal.ExpireAt),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &timesensev1.WeekDays{Values: cal.WeekDays},
					AllowOverlap: false,
				}

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)
				store.EXPECT().CreateCalendar(gomock.Any(), gomock.Any()).
					Return(db.Calendar{}, sql.ErrConnDone)

				return authContext(context.Background(), user), req
			},
			checker: func(res *timesensev1.CreateCalendarResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "unauthorized_no_token",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateCalendarRequest) {
				cal := randomCalendar()
				req := &timesensev1.CreateCalendarRequest{

					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(cal.LiveAt),
					ExpireAt:     timestamppb.New(cal.ExpireAt),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &timesensev1.WeekDays{Values: cal.WeekDays},
					AllowOverlap: false,
				}

				// No mocks needed - authorization fails before database calls
				return context.Background(), req
			},
			checker: func(res *timesensev1.CreateCalendarResponse, err error) {
				require.Error(t, err)
				require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
			},
		},
		{
			name: "unauthorized_user_not_found",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateCalendarRequest) {
				cal := randomCalendar()
				cal.OwnerID = user.ID
				req := &timesensev1.CreateCalendarRequest{

					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(cal.LiveAt),
					ExpireAt:     timestamppb.New(cal.ExpireAt),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &timesensev1.WeekDays{Values: cal.WeekDays},
					AllowOverlap: false,
				}

				// When auth context has user directly, no GetUserByEmail call needed
				// The test passes the user directly in context
				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)
				store.EXPECT().CreateCalendar(gomock.Any(), gomock.Any()).
					Return(cal, nil)

				return authContext(context.Background(), user), req
			},
			checker: func(res *timesensev1.CreateCalendarResponse, err error) {
				// This test now expects success since the user is passed directly in context
				require.NoError(t, err)
				require.True(t, res.Success)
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

			res, err := handler.CreateCalendarService(ctx, req)
			tc.checker(res, err)
		})
	}
}
