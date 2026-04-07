package api

import (
	"context"
	"database/sql"
	"testing"
	"time"

	mockdb "github.com/MaraSystems/timesense/db/mock"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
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

// ============== CreateCalendar ==============

func TestCreateCalendarAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *pb.CreateCalendarRequest
		checker func(res *pb.CreateCalendarResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *pb.CreateCalendarRequest {
				cal := randomCalendarAPI()
				now := time.Now()

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)

				store.EXPECT().CreateCalendar(gomock.Any(), gomock.Any()).
					Return(cal, nil)

				return &pb.CreateCalendarRequest{
					OwnerId:      cal.OwnerID,
					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt:     timestamppb.New(now.Add(30 * 24 * time.Hour)),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &pb.WeekDays{Values: cal.WeekDays},
					AllowOverlap: false,
				}
			},
			checker: func(res *pb.CreateCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Calendar created successfully", res.Message)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "success_with_allow_overlap",
			builder: func(store *mockdb.MockStore) *pb.CreateCalendarRequest {
				cal := randomCalendarAPI()
				now := time.Now()

				store.EXPECT().CreateCalendar(gomock.Any(), gomock.Any()).
					Return(cal, nil)

				return &pb.CreateCalendarRequest{
					OwnerId:      cal.OwnerID,
					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt:     timestamppb.New(now.Add(30 * 24 * time.Hour)),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &pb.WeekDays{Values: cal.WeekDays},
					AllowOverlap: true,
				}
			},
			checker: func(res *pb.CreateCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "calendar_overlap",
			builder: func(store *mockdb.MockStore) *pb.CreateCalendarRequest {
				cal := randomCalendarAPI()
				now := time.Now()
				existingCal := randomCalendarAPI()

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{existingCal}, nil)

				return &pb.CreateCalendarRequest{
					OwnerId:      cal.OwnerID,
					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt:     timestamppb.New(now.Add(30 * 24 * time.Hour)),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &pb.WeekDays{Values: cal.WeekDays},
					AllowOverlap: false,
				}
			},
			checker: func(res *pb.CreateCalendarResponse, err error) {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, codes.AlreadyExists, st.Code())
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *pb.CreateCalendarRequest {
				cal := randomCalendarAPI()
				now := time.Now()

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)

				store.EXPECT().CreateCalendar(gomock.Any(), gomock.Any()).
					Return(db.Calendar{}, sql.ErrConnDone)

				return &pb.CreateCalendarRequest{
					OwnerId:      cal.OwnerID,
					Title:        cal.Title,
					SlotDuration: cal.SlotDuration,
					LiveAt:       timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt:     timestamppb.New(now.Add(30 * 24 * time.Hour)),
					StartTime:    cal.StartTime,
					StopTime:     cal.StopTime,
					WeekDays:     &pb.WeekDays{Values: cal.WeekDays},
					AllowOverlap: false,
				}
			},
			checker: func(res *pb.CreateCalendarResponse, err error) {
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

			res, err := server.CreateCalendar(context.Background(), req)
			tc.checker(res, err)
		})
	}
}

// ============== GetCalendar ==============

func TestGetCalendarAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *pb.GetCalendarRequest
		checker func(res *pb.GetCalendarResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *pb.GetCalendarRequest {
				cal := randomCalendarAPI()
				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				return &pb.GetCalendarRequest{Id: cal.ID}
			},
			checker: func(res *pb.GetCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Calendar retrieved successfully", res.Message)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "not_found",
			builder: func(store *mockdb.MockStore) *pb.GetCalendarRequest {
				id := utils.RandomInt(1, 1000)
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrNoRows)
				return &pb.GetCalendarRequest{Id: id}
			},
			checker: func(res *pb.GetCalendarResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *pb.GetCalendarRequest {
				id := utils.RandomInt(1, 1000)
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrConnDone)
				return &pb.GetCalendarRequest{Id: id}
			},
			checker: func(res *pb.GetCalendarResponse, err error) {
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
		builder func(store *mockdb.MockStore) *pb.DeleteCalendarRequest
		checker func(res *pb.DeleteCalendarResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *pb.DeleteCalendarRequest {
				id := utils.RandomInt(1, 1000)
				store.EXPECT().DeleteCalendar(gomock.Any(), id).Return(nil)
				return &pb.DeleteCalendarRequest{Id: id}
			},
			checker: func(res *pb.DeleteCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Calendar deleted successfully", res.Message)
			},
		},
		{
			name: "not_found",
			builder: func(store *mockdb.MockStore) *pb.DeleteCalendarRequest {
				id := utils.RandomInt(1, 1000)
				store.EXPECT().DeleteCalendar(gomock.Any(), id).
					Return(sql.ErrNoRows)
				return &pb.DeleteCalendarRequest{Id: id}
			},
			checker: func(res *pb.DeleteCalendarResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *pb.DeleteCalendarRequest {
				id := utils.RandomInt(1, 1000)
				store.EXPECT().DeleteCalendar(gomock.Any(), id).
					Return(sql.ErrConnDone)
				return &pb.DeleteCalendarRequest{Id: id}
			},
			checker: func(res *pb.DeleteCalendarResponse, err error) {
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

			res, err := server.DeleteCalendar(context.Background(), req)
			tc.checker(res, err)
		})
	}
}

// ============== UpdateCalendar ==============

func TestUpdateCalendarAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *pb.UpdateCalendarRequest
		checker func(res *pb.UpdateCalendarResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *pb.UpdateCalendarRequest {
				cal := randomCalendarAPI()
				updatedCal := cal
				updatedCal.Title = "Updated Title"

				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)

				store.EXPECT().UpdateCalendar(gomock.Any(), gomock.Any()).
					Return(updatedCal, nil)

				title := "Updated Title"
				return &pb.UpdateCalendarRequest{
					Id:           cal.ID,
					OwnerId:      cal.OwnerID,
					Title:        &title,
					AllowOverlap: true,
				}
			},
			checker: func(res *pb.UpdateCalendarResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Calendar updated successfully", res.Message)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "not_found",
			builder: func(store *mockdb.MockStore) *pb.UpdateCalendarRequest {
				id := utils.RandomInt(1, 1000)
				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrNoRows)

				title := "Updated"
				return &pb.UpdateCalendarRequest{
					Id:           id,
					OwnerId:      utils.RandomInt(1, 100),
					Title:        &title,
					AllowOverlap: true,
				}
			},
			checker: func(res *pb.UpdateCalendarResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *pb.UpdateCalendarRequest {
				cal := randomCalendarAPI()

				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)

				store.EXPECT().UpdateCalendar(gomock.Any(), gomock.Any()).
					Return(db.Calendar{}, sql.ErrConnDone)

				title := "Updated"
				return &pb.UpdateCalendarRequest{
					Id:           cal.ID,
					OwnerId:      cal.OwnerID,
					Title:        &title,
					AllowOverlap: true,
				}
			},
			checker: func(res *pb.UpdateCalendarResponse, err error) {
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

			res, err := server.UpdateCalendar(context.Background(), req)
			tc.checker(res, err)
		})
	}
}

// ============== ListCalendars ==============

func TestListCalendarsAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *pb.ListCalendarsRequest
		checker func(res *pb.ListCalendarsResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *pb.ListCalendarsRequest {
				calendars := []db.Calendar{randomCalendarAPI(), randomCalendarAPI()}
				ownerID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)

				store.EXPECT().ListCalendars(gomock.Any(), gomock.Any()).
					Return(calendars, nil)

				return &pb.ListCalendarsRequest{
					OwnerId: ownerID,
					Limit:   limit,
					Offset:  offset,
				}
			},
			checker: func(res *pb.ListCalendarsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Len(t, res.Data.Data, 2)
			},
		},
		{
			name: "empty_list",
			builder: func(store *mockdb.MockStore) *pb.ListCalendarsRequest {
				ownerID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)

				store.EXPECT().ListCalendars(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)

				return &pb.ListCalendarsRequest{
					OwnerId: ownerID,
					Limit:   limit,
					Offset:  offset,
				}
			},
			checker: func(res *pb.ListCalendarsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Empty(t, res.Data.Data)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *pb.ListCalendarsRequest {
				ownerID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)

				store.EXPECT().ListCalendars(gomock.Any(), gomock.Any()).
					Return(nil, sql.ErrConnDone)

				return &pb.ListCalendarsRequest{
					OwnerId: ownerID,
					Limit:   limit,
					Offset:  offset,
				}
			},
			checker: func(res *pb.ListCalendarsResponse, err error) {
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

			res, err := server.ListCalendars(context.Background(), req)
			tc.checker(res, err)
		})
	}
}

// ============== ListCalendarsInRange ==============

func TestListCalendarsInRangeAPI(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *pb.ListCalendarsInRangeRequest
		checker func(res *pb.ListCalendarsInRangeResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *pb.ListCalendarsInRangeRequest {
				calendars := []db.Calendar{randomCalendarAPI()}
				ownerID := utils.RandomInt(1, 100)
				now := time.Now()

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return(calendars, nil)

				return &pb.ListCalendarsInRangeRequest{
					OwnerId:   ownerID,
					LiveAt:    timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt:  timestamppb.New(now.Add(30 * 24 * time.Hour)),
					StartTime: 540,
					StopTime:  1020,
					Limit:     10,
					Offset:    0,
				}
			},
			checker: func(res *pb.ListCalendarsInRangeResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Len(t, res.Data.Data, 1)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *pb.ListCalendarsInRangeRequest {
				ownerID := utils.RandomInt(1, 100)
				now := time.Now()

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return(nil, sql.ErrConnDone)

				return &pb.ListCalendarsInRangeRequest{
					OwnerId:   ownerID,
					LiveAt:    timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt:  timestamppb.New(now.Add(30 * 24 * time.Hour)),
					StartTime: 540,
					StopTime:  1020,
					Limit:     10,
					Offset:    0,
				}
			},
			checker: func(res *pb.ListCalendarsInRangeResponse, err error) {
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
		builder func(store *mockdb.MockStore) *pb.GetCalendarSlotsRequest
		checker func(res *pb.GetCalendarSlotsResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *pb.GetCalendarSlotsRequest {
				cal := randomCalendarAPI()
				cal.WeekDays = []int32{0, 1, 2, 3, 4, 5, 6} // Valid cron weekdays
				now := time.Now()

				store.EXPECT().GetCalendar(gomock.Any(), cal.ID).
					Return(cal, nil)
				store.EXPECT().ListCalendarAppointments(gomock.Any(), cal.ID).
					Return([]db.Appointment{}, nil)

				return &pb.GetCalendarSlotsRequest{
					Id:       cal.ID,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(72 * time.Hour)),
				}
			},
			checker: func(res *pb.GetCalendarSlotsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "not_found",
			builder: func(store *mockdb.MockStore) *pb.GetCalendarSlotsRequest {
				id := utils.RandomInt(1, 1000)
				now := time.Now()

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrNoRows)

				return &pb.GetCalendarSlotsRequest{
					Id:       id,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(72 * time.Hour)),
				}
			},
			checker: func(res *pb.GetCalendarSlotsResponse, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *pb.GetCalendarSlotsRequest {
				id := utils.RandomInt(1, 1000)
				now := time.Now()

				store.EXPECT().GetCalendar(gomock.Any(), id).
					Return(db.Calendar{}, sql.ErrConnDone)

				return &pb.GetCalendarSlotsRequest{
					Id:       id,
					LiveAt:   timestamppb.New(now.Add(24 * time.Hour)),
					ExpireAt: timestamppb.New(now.Add(72 * time.Hour)),
				}
			},
			checker: func(res *pb.GetCalendarSlotsResponse, err error) {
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
