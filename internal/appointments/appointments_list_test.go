package appointments

import (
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

func randomAppointmentList(count int) []db.Appointment {
	appointments := make([]db.Appointment, count)
	for i := 0; i < count; i++ {
		appointments[i] = randomAppointment()
	}
	return appointments
}

func TestListAppointments(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *timesensev1.ListAppointmentsRequest
		checker func(res *timesensev1.ListAppointmentsResponse, err error)
	}{
		{
			name: "success_with_appointments",
			builder: func(store *mockdb.MockStore) *timesensev1.ListAppointmentsRequest {
				appointments := randomAppointmentList(3)
				calendarID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)
				now := time.Now()
				expireAt := now.Add(24 * time.Hour)

				store.EXPECT().ListAppointments(gomock.Any(), db.ListAppointmentsParams{
					CalendarID: calendarID,
					PageSize:   limit + 1,
					PageOffset: offset * limit,
				}).Return(appointments, nil)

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
				require.Len(t, res.Data, 3)
			},
		},
		{
			name: "success_empty_list",
			builder: func(store *mockdb.MockStore) *timesensev1.ListAppointmentsRequest {
				calendarID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)
				now := time.Now()
				expireAt := now.Add(24 * time.Hour)

				store.EXPECT().ListAppointments(gomock.Any(), db.ListAppointmentsParams{
					CalendarID: calendarID,
					PageSize:   limit + 1,
					PageOffset: offset * limit,
				}).Return([]db.Appointment{}, nil)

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
			name: "success_with_pagination",
			builder: func(store *mockdb.MockStore) *timesensev1.ListAppointmentsRequest {
				appointments := randomAppointmentList(12)
				calendarID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)
				now := time.Now()
				expireAt := now.Add(24 * time.Hour)

				store.EXPECT().ListAppointments(gomock.Any(), db.ListAppointmentsParams{
					CalendarID: calendarID,
					PageSize:   limit + 1,
					PageOffset: offset * limit,
				}).Return(appointments, nil)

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
				require.Len(t, res.Data, 10)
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
			res, err := handler.ListAppointmentsService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}
