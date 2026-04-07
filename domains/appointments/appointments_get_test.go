package appointments

import (
	"database/sql"
	"strings"
	"testing"
	"time"

	mockdb "github.com/MaraSystems/timesense/db/mock"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	"github.com/golang/mock/gomock"
	"github.com/redis/go-redis/v9"
)

func randomAppointment() db.Appointment {
	now := time.Now()
	liveAt := now.Add(24 * time.Hour)
	expireAt := now.Add(30 * 24 * time.Hour)

	return db.Appointment{
		ID:         utils.RandomInt(1, 1000),
		CalendarID: utils.RandomInt(1, 100),
		BookerID:   utils.RandomInt(1, 100),
		Title:      "Test Appointment",
		StartTime:  540,  // 9:00 AM in minutes
		StopTime:   600,  // 10:00 AM in minutes
		Days:       []int32{1, 2, 3, 4, 5},
		Recurrence: db.RecurrenceTypeWeekly,
		LiveAt:     liveAt,
		ExpireAt:   expireAt,
		CreatedAt: sql.NullTime{Time: now, Valid: true},
		UpdatedAt: sql.NullTime{Time: now, Valid: true},
	}
}

func TestGetAppointment(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *pb.GetAppointmentRequest
		checker func(res *pb.GetAppointmentResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *pb.GetAppointmentRequest {
				apt := randomAppointment()
				store.EXPECT().GetAppointment(gomock.Any(), apt.ID).
					Return(apt, nil)
				return &pb.GetAppointmentRequest{Id: apt.ID}
			},
			checker: func(res *pb.GetAppointmentResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Appointment retrieved successfully", res.Message)
				require.NotNil(t, res.Data)
			},
		},
		{
			name: "not_found",
			builder: func(store *mockdb.MockStore) *pb.GetAppointmentRequest {
				id := utils.RandomInt(1, 1000)
				store.EXPECT().GetAppointment(gomock.Any(), id).
					Return(db.Appointment{}, sql.ErrNoRows)
				return &pb.GetAppointmentRequest{Id: id}
			},
			checker: func(res *pb.GetAppointmentResponse, err error) {
				require.Error(t, err)
				require.Equal(t, ErrAppointmentDoesNotExist, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *pb.GetAppointmentRequest {
				id := utils.RandomInt(1, 1000)
				store.EXPECT().GetAppointment(gomock.Any(), id).
					Return(db.Appointment{}, sql.ErrConnDone)
				return &pb.GetAppointmentRequest{Id: id}
			},
			checker: func(res *pb.GetAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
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

			handler := NewHandler(config, store, cache)
			res, err := handler.GetAppointmentService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}