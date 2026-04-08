package api

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	mockdb "github.com/MaraSystems/timesense/db/mock"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/interceptors"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	"github.com/golang/mock/gomock"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func randomCalendarAPI() db.Calendar {
	now := time.Now()
	return db.Calendar{
		ID:           utils.RandomInt(1, 1000),
		OwnerID:      utils.RandomInt(1, 100),
		Title:        "Test Calendar",
		SlotDuration: 30,
		LiveAt:       now.Add(24 * time.Hour),
		ExpireAt:     now.Add(30 * 24 * time.Hour),
		StartTime:    540,
		StopTime:     1020,
		WeekDays:     []int32{1, 2, 3, 4, 5},
		CreatedAt:    sql.NullTime{Time: now, Valid: true},
		UpdatedAt:    sql.NullTime{Time: now, Valid: true},
	}
}

func testUserAPI() db.User {
	return db.User{
		ID:    1,
		Email: "test@example.com",
	}
}

func authContextAPI(ctx context.Context, user db.User) context.Context {
	payload := &utils.TokenPayload{
		ID:    uuid.New(),
		Email: user.Email,
	}
	return context.WithValue(ctx, interceptors.AuthKey, payload)
}

// ============== CreateCalendar ==============

func TestCreateCalendarAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateCalendarRequest)
		checker func(res *timesensev1.CreateCalendarResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateCalendarRequest) {
				cal := randomCalendarAPI()
				cal.OwnerID = user.ID
				now := time.Now()

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)
				store.EXPECT().CreateCalendar(gomock.Any(), gomock.Any()).
					Return(cal, nil)

				return authContextAPI(context.Background(), user), &timesensev1.CreateCalendarRequest{
					
					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt:     timestamppb.New(now.Add(30 * 24 * time.Hour)),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &timesensev1.WeekDays{Values: cal.WeekDays},
					AllowOverlap: false,
				}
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
				cal := randomCalendarAPI()
				cal.OwnerID = user.ID
				now := time.Now()

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().CreateCalendar(gomock.Any(), gomock.Any()).
					Return(cal, nil)

				return authContextAPI(context.Background(), user), &timesensev1.CreateCalendarRequest{
					
					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt:     timestamppb.New(now.Add(30 * 24 * time.Hour)),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &timesensev1.WeekDays{Values: cal.WeekDays},
					AllowOverlap: true,
				}
			},
			checker: func(res *timesensev1.CreateCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "calendar_overlap",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateCalendarRequest) {
				cal := randomCalendarAPI()
				cal.OwnerID = user.ID
				now := time.Now()
				existingCal := randomCalendarAPI()

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{existingCal}, nil)

				return authContextAPI(context.Background(), user), &timesensev1.CreateCalendarRequest{
					
					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt:     timestamppb.New(now.Add(30 * 24 * time.Hour)),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &timesensev1.WeekDays{Values: cal.WeekDays},
					AllowOverlap: false,
				}
			},
			checker: func(res *timesensev1.CreateCalendarResponse, err error) {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, codes.AlreadyExists, st.Code())
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateCalendarRequest) {
				cal := randomCalendarAPI()
				cal.OwnerID = user.ID
				now := time.Now()

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)
				store.EXPECT().CreateCalendar(gomock.Any(), gomock.Any()).
					Return(db.Calendar{}, sql.ErrConnDone)

				return authContextAPI(context.Background(), user), &timesensev1.CreateCalendarRequest{
					
					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt:     timestamppb.New(now.Add(30 * 24 * time.Hour)),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &timesensev1.WeekDays{Values: cal.WeekDays},
					AllowOverlap: false,
				}
			},
			checker: func(res *timesensev1.CreateCalendarResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "unauthorized_no_token",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.CreateCalendarRequest) {
				cal := randomCalendarAPI()
				now := time.Now()

				return context.Background(), &timesensev1.CreateCalendarRequest{
					
					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt:     timestamppb.New(now.Add(30 * 24 * time.Hour)),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &timesensev1.WeekDays{Values: cal.WeekDays},
					AllowOverlap: false,
				}
			},
			checker: func(res *timesensev1.CreateCalendarResponse, err error) {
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
			user := testUserAPI()
			ctx, req := tc.builder(store, user)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})
			cache.FlushAll(context.Background())

			server, err := TestServer(store, cache)
			require.NoError(t, err)

			res, err := server.CreateCalendar(ctx, req)
			tc.checker(res, err)
		})
	}
}

// ============== GetCalendar ==============

func TestGetCalendarAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *timesensev1.GetCalendarRequest
		checker func(res *timesensev1.GetCalendarResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *timesensev1.GetCalendarRequest {
				cal := randomCalendarAPI()
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				return &timesensev1.GetCalendarRequest{Id: cal.ID}
			},
			checker: func(res *timesensev1.GetCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Calendar retrieved successfully", res.Message)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "not_found",
			builder: func(store *mockdb.MockStore) *timesensev1.GetCalendarRequest {
				id := utils.RandomInt(1, 1000)
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrNoRows)
				return &timesensev1.GetCalendarRequest{Id: id}
			},
			checker: func(res *timesensev1.GetCalendarResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *timesensev1.GetCalendarRequest {
				id := utils.RandomInt(1, 1000)
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrConnDone)
				return &timesensev1.GetCalendarRequest{Id: id}
			},
			checker: func(res *timesensev1.GetCalendarResponse, err error) {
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

			res, err := server.GetCalendar(context.Background(), req)
			tc.checker(res, err)
		})
	}
}

// ============== DeleteCalendar ==============

func TestDeleteCalendarAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.DeleteCalendarRequest)
		checker func(res *timesensev1.DeleteCalendarResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.DeleteCalendarRequest) {
				cal := randomCalendarAPI()
				cal.ID = utils.RandomInt(1, 1000)
				cal.OwnerID = user.ID

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().DeleteCalendar(gomock.Any(), cal.ID).Return(nil)

				return authContextAPI(context.Background(), user), &timesensev1.DeleteCalendarRequest{Id: cal.ID}
			},
			checker: func(res *timesensev1.DeleteCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Calendar deleted successfully", res.Message)
			},
		},
		{
			name: "not_found",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.DeleteCalendarRequest) {
				id := utils.RandomInt(1, 1000)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrNoRows)

				return authContextAPI(context.Background(), user), &timesensev1.DeleteCalendarRequest{Id: id}
			},
			checker: func(res *timesensev1.DeleteCalendarResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.DeleteCalendarRequest) {
				cal := randomCalendarAPI()
				cal.ID = utils.RandomInt(1, 1000)
				cal.OwnerID = user.ID

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().DeleteCalendar(gomock.Any(), cal.ID).
					Return(sql.ErrConnDone)

				return authContextAPI(context.Background(), user), &timesensev1.DeleteCalendarRequest{Id: cal.ID}
			},
			checker: func(res *timesensev1.DeleteCalendarResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "unauthorized_no_token",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.DeleteCalendarRequest) {
				id := utils.RandomInt(1, 1000)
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
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.DeleteCalendarRequest) {
				cal := randomCalendarAPI()
				cal.ID = utils.RandomInt(1, 1000)
				cal.OwnerID = 999 // Different owner

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)

				return authContextAPI(context.Background(), user), &timesensev1.DeleteCalendarRequest{Id: cal.ID}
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
			user := testUserAPI()
			ctx, req := tc.builder(store, user)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})
			cache.FlushAll(context.Background())

			server, err := TestServer(store, cache)
			require.NoError(t, err)

			res, err := server.DeleteCalendar(ctx, req)
			tc.checker(res, err)
		})
	}
}

// ============== UpdateCalendar ==============

func TestUpdateCalendarAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.UpdateCalendarRequest)
		checker func(res *timesensev1.UpdateCalendarResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.UpdateCalendarRequest) {
				cal := randomCalendarAPI()
				cal.OwnerID = user.ID
				updatedCal := cal
				updatedCal.Title = "Updated Title"

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().UpdateCalendar(gomock.Any(), gomock.Any()).
					Return(updatedCal, nil)

				title := "Updated Title"
				return authContextAPI(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id:           cal.ID,
					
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
			name: "not_found",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.UpdateCalendarRequest) {
				id := utils.RandomInt(1, 1000)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrNoRows)

				title := "Updated"
				return authContextAPI(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id:           id,
					
					Title:        &title,
					AllowOverlap: true,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.UpdateCalendarRequest) {
				cal := randomCalendarAPI()
				cal.OwnerID = user.ID

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().UpdateCalendar(gomock.Any(), gomock.Any()).
					Return(db.Calendar{}, sql.ErrConnDone)

				title := "Updated"
				return authContextAPI(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id:           cal.ID,
					
					Title:        &title,
					AllowOverlap: true,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "unauthorized_no_token",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.UpdateCalendarRequest) {
				cal := randomCalendarAPI()
				title := "Updated"
				return context.Background(), &timesensev1.UpdateCalendarRequest{
					Id:           cal.ID,
					
					Title:        &title,
					AllowOverlap: true,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, codes.Unauthenticated, st.Code())
			},
		},
		{
			name: "permission_denied_not_owner",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.UpdateCalendarRequest) {
				cal := randomCalendarAPI()
				cal.OwnerID = 999 // Different owner

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)

				title := "Updated"
				return authContextAPI(context.Background(), user), &timesensev1.UpdateCalendarRequest{
					Id:           cal.ID,
					
					Title:        &title,
					AllowOverlap: true,
				}
			},
			checker: func(res *timesensev1.UpdateCalendarResponse, err error) {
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
			user := testUserAPI()
			ctx, req := tc.builder(store, user)

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})
			cache.FlushAll(context.Background())

			server, err := TestServer(store, cache)
			require.NoError(t, err)

			res, err := server.UpdateCalendar(ctx, req)
			tc.checker(res, err)
		})
	}
}

// ============== ListCalendars ==============

func TestListCalendarsAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.ListCalendarsRequest)
		checker func(res *timesensev1.ListCalendarsResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.ListCalendarsRequest) {
				calendars := []db.Calendar{randomCalendarAPI(), randomCalendarAPI()}
				limit := int32(10)
				offset := int32(0)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().ListCalendars(gomock.Any(), gomock.Any()).
					Return(calendars, nil)

				return authContextAPI(context.Background(), user), &timesensev1.ListCalendarsRequest{
					Limit:  limit,
					Offset: offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Len(t, res.Data.Data, 2)
			},
		},
		{
			name: "empty_list",
			builder: func(store *mockdb.MockStore, user db.User) (context.Context, *timesensev1.ListCalendarsRequest) {
				limit := int32(10)
				offset := int32(0)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().ListCalendars(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)

				return authContextAPI(context.Background(), user), &timesensev1.ListCalendarsRequest{
					Limit:  limit,
					Offset: offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Empty(t, res.Data.Data)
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

				return authContextAPI(context.Background(), user), &timesensev1.ListCalendarsRequest{
					Limit:  limit,
					Offset: offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsResponse, err error) {
				require.Error(t, err)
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
			cache.FlushAll(context.Background())

			server, err := TestServer(store, cache)
			require.NoError(t, err)

			res, err := server.ListCalendars(ctx, req)
			tc.checker(res, err)
		})
	}
}

// ============== ListCalendarsInRange ==============

func TestListCalendarsInRangeAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *timesensev1.ListCalendarsInRangeRequest
		checker func(res *timesensev1.ListCalendarsInRangeResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *timesensev1.ListCalendarsInRangeRequest {
				calendars := []db.Calendar{randomCalendarAPI()}
				now := time.Now()

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return(calendars, nil)

				return &timesensev1.ListCalendarsInRangeRequest{
					LiveAt:    timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt:  timestamppb.New(now.Add(30 * 24 * time.Hour)),
					StartTime: 540,
					StopTime:  1020,
					Limit:     10,
					Offset:    0,
				}
			},
			checker: func(res *timesensev1.ListCalendarsInRangeResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Len(t, res.Data.Data, 1)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *timesensev1.ListCalendarsInRangeRequest {
				now := time.Now()

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return(nil, sql.ErrConnDone)

				return &timesensev1.ListCalendarsInRangeRequest{
					
					LiveAt:    timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt:  timestamppb.New(now.Add(30 * 24 * time.Hour)),
					StartTime: 540,
					StopTime:  1020,
					Limit:     10,
					Offset:    0,
				}
			},
			checker: func(res *timesensev1.ListCalendarsInRangeResponse, err error) {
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

			res, err := server.ListCalendarsInRange(context.Background(), req)
			tc.checker(res, err)
		})
	}
}

// ============== GetCalendarSlots ==============

func TestGetCalendarSlotsAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *timesensev1.GetCalendarSlotsRequest
		checker func(res *timesensev1.GetCalendarSlotsResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *timesensev1.GetCalendarSlotsRequest {
				cal := randomCalendarAPI()
				cal.WeekDays = []int32{0, 1, 2, 3, 4, 5, 6} // Valid cron weekdays
				now := time.Now()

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
			},
		},
		{
			name: "not_found",
			builder: func(store *mockdb.MockStore) *timesensev1.GetCalendarSlotsRequest {
				id := utils.RandomInt(1, 1000)
				now := time.Now()

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrNoRows)

				return &timesensev1.GetCalendarSlotsRequest{
					Id:       id,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(72 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetCalendarSlotsResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *timesensev1.GetCalendarSlotsRequest {
				id := utils.RandomInt(1, 1000)
				now := time.Now()

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrConnDone)

				return &timesensev1.GetCalendarSlotsRequest{
					Id:       id,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(72 * time.Hour)),
				}
			},
			checker: func(res *timesensev1.GetCalendarSlotsResponse, err error) {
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

			res, err := server.GetCalendarSlots(context.Background(), req)
			tc.checker(res, err)
		})
	}
}