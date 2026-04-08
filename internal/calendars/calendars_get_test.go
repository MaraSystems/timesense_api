package calendars

import (
	"database/sql"
	"strings"
	"testing"

	mockdb "github.com/MaraSystems/timesense/db/mock"
	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	"github.com/golang/mock/gomock"
	"github.com/redis/go-redis/v9"
)

func TestGetCalendar(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *timesensev1.GetCalendarRequest
		checker func(res *timesensev1.GetCalendarResponse, err error)
	}{
		{
			name: "success",
			builder: func(store *mockdb.MockStore) *timesensev1.GetCalendarRequest {
				cal := randomCalendar()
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
				require.Equal(t, ErrCalendarDoesNotExist, err)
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
			res, err := handler.GetCalendarService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}
