package appointments

import (
	"database/sql"
	"strings"
	"testing"

	mockdb "github.com/MaraSystems/timesense/db/mock"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	"github.com/golang/mock/gomock"
	"github.com/redis/go-redis/v9"
)

func TestDeleteAppointment(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *timesensev1.DeleteAppointmentRequest
		checker func(res *timesensev1.DeleteAppointmentResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *timesensev1.DeleteAppointmentRequest {
				id := utils.RandomInt(1, 1000)
				bookerID := utils.RandomInt(1, 100)
				store.EXPECT().DeleteAppointment(gomock.Any(), id).
					Return(nil)
				return &timesensev1.DeleteAppointmentRequest{Id: id, BookerId: bookerID}
			},
			checker: func(res *timesensev1.DeleteAppointmentResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, "Appointment deleted successfully", res.Message)
			},
		},
		{
			name: "not_found",
			builder: func(store *mockdb.MockStore) *timesensev1.DeleteAppointmentRequest {
				id := utils.RandomInt(1, 1000)
				bookerID := utils.RandomInt(1, 100)
				store.EXPECT().DeleteAppointment(gomock.Any(), id).
					Return(sql.ErrNoRows)
				return &timesensev1.DeleteAppointmentRequest{Id: id, BookerId: bookerID}
			},
			checker: func(res *timesensev1.DeleteAppointmentResponse, err error) {
				require.Error(t, err)
				require.Equal(t, ErrAppointmentDoesNotExist, err)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *timesensev1.DeleteAppointmentRequest {
				id := utils.RandomInt(1, 1000)
				bookerID := utils.RandomInt(1, 100)
				store.EXPECT().DeleteAppointment(gomock.Any(), id).
					Return(sql.ErrConnDone)
				return &timesensev1.DeleteAppointmentRequest{Id: id, BookerId: bookerID}
			},
			checker: func(res *timesensev1.DeleteAppointmentResponse, err error) {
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
			res, err := handler.DeleteAppointmentService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}
