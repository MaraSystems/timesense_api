package appointments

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
)

func TestDeleteAppointment(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.DeleteAppointmentRequest)
		checker func(res *timesensev1.DeleteAppointmentResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.DeleteAppointmentRequest) {
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				appointment := db.Appointment{
					ID:         1,
					CalendarID: 1,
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
				store.EXPECT().DeleteAppointment(gomock.Any(), appointment.ID).
					Return(nil)

				return authContextAppointment(context.Background(), user), &timesensev1.DeleteAppointmentRequest{Id: appointment.ID}
			},
			checker: func(res *timesensev1.DeleteAppointmentResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Appointment deleted successfully", res.Message)
			},
		},
		{
			name: "not_found",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.DeleteAppointmentRequest) {
				cache.FlushAll(context.Background())

				id := int64(999)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetAppointment(gomock.Any(), id).
					Return(db.Appointment{}, sql.ErrNoRows)

				return authContextAppointment(context.Background(), user), &timesensev1.DeleteAppointmentRequest{Id: id}
			},
			checker: func(res *timesensev1.DeleteAppointmentResponse, err error) {
				require.Error(t, err)
				require.Equal(t, ErrAppointmentDoesNotExist, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.DeleteAppointmentRequest) {
				cache.FlushAll(context.Background())

				id := int64(888)

				store.EXPECT().GetUserByEmail(gomock.Any(), user.Email).
					Return(user, nil)
				store.EXPECT().GetAppointment(gomock.Any(), id).
					Return(db.Appointment{}, sql.ErrConnDone)

				return authContextAppointment(context.Background(), user), &timesensev1.DeleteAppointmentRequest{Id: id}
			},
			checker: func(res *timesensev1.DeleteAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "internal_error_on_delete",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.DeleteAppointmentRequest) {
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				appointment := db.Appointment{
					ID:         777,
					CalendarID: 1,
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
				store.EXPECT().DeleteAppointment(gomock.Any(), appointment.ID).
					Return(sql.ErrConnDone)

				return authContextAppointment(context.Background(), user), &timesensev1.DeleteAppointmentRequest{Id: appointment.ID}
			},
			checker: func(res *timesensev1.DeleteAppointmentResponse, err error) {
				require.Error(t, err)
				require.True(t, strings.Contains(err.Error(), "internal server error"))
			},
		},
		{
			name: "unauthorized_no_token",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.DeleteAppointmentRequest) {
				cache.FlushAll(context.Background())

				return context.Background(), &timesensev1.DeleteAppointmentRequest{Id: 1}
			},
			checker: func(res *timesensev1.DeleteAppointmentResponse, err error) {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, codes.Unauthenticated, st.Code())
			},
		},
		{
			name: "permission_denied_not_owner",
			builder: func(store *mockdb.MockStore, cache *redis.Client, user db.User) (context.Context, *timesensev1.DeleteAppointmentRequest) {
				cache.FlushAll(context.Background())

				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				appointment := db.Appointment{
					ID:         666,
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

				return authContextAppointment(context.Background(), user), &timesensev1.DeleteAppointmentRequest{Id: appointment.ID}
			},
			checker: func(res *timesensev1.DeleteAppointmentResponse, err error) {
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
			user := testUserAppointment()

			config := utils.TestConfig()
			cache := redis.NewClient(&redis.Options{
				Addr:     config.CacheSource,
				Password: "",
				DB:       0,
			})

			ctx, req := tc.builder(store, cache, user)

			handler := NewHandler(config, store, cache)
			res, err := handler.DeleteAppointmentService(ctx, req)
			tc.checker(res, err)
		})
	}
}