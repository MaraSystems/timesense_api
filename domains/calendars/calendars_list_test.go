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

func randomCalendarList(count int) []db.Calendar {
	calendars := make([]db.Calendar, count)
	for i := 0; i < count; i++ {
		calendars[i] = randomCalendar()
	}
	return calendars
}

func TestListCalendars(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *timesensev1.ListCalendarsRequest
		checker func(res *timesensev1.ListCalendarsResponse, err error)
	}{
		{
			name: "success_with_calendars",
			builder: func(store *mockdb.MockStore) *timesensev1.ListCalendarsRequest {
				calendars := randomCalendarList(3)
				ownerID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)

				store.EXPECT().ListCalendars(gomock.Any(), db.ListCalendarsParams{
					OwnerID: ownerID,
					Limit:   limit + 1, // +1 for pagination
					Offset:  offset * limit,
				}).Return(calendars, nil)

				return &timesensev1.ListCalendarsRequest{
					OwnerId: ownerID,
					Limit:   limit,
					Offset:  offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Len(t, res.Data.Data, 3)
				require.False(t, res.Data.Next)
			},
		},
		{
			name: "success_with_pagination",
			builder: func(store *mockdb.MockStore) *timesensev1.ListCalendarsRequest {
				// Need 12 items: 11 get returned (indices 0-10 where i > 10 is false)
				// and 12th item (index 11) triggers next=true since 11 > 10
				calendars := randomCalendarList(12)
				ownerID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)

				store.EXPECT().ListCalendars(gomock.Any(), db.ListCalendarsParams{
					OwnerID: ownerID,
					Limit:   limit + 1,
					Offset:  offset * limit,
				}).Return(calendars, nil)

				return &timesensev1.ListCalendarsRequest{
					OwnerId: ownerID,
					Limit:   limit,
					Offset:  offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Len(t, res.Data.Data, 11) // Indices 0-10 where i > 10 is false
				require.True(t, res.Data.Next)    // Index 11 triggered next=true
			},
		},
		{
			name: "success_empty_list",
			builder: func(store *mockdb.MockStore) *timesensev1.ListCalendarsRequest {
				ownerID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)

				store.EXPECT().ListCalendars(gomock.Any(), db.ListCalendarsParams{
					OwnerID: ownerID,
					Limit:   limit + 1,
					Offset:  offset * limit,
				}).Return([]db.Calendar{}, nil)

				return &timesensev1.ListCalendarsRequest{
					OwnerId: ownerID,
					Limit:   limit,
					Offset:  offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Empty(t, res.Data.Data)
				require.False(t, res.Data.Next)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *timesensev1.ListCalendarsRequest {
				ownerID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)

				store.EXPECT().ListCalendars(gomock.Any(), gomock.Any()).
					Return(nil, sql.ErrConnDone)

				return &timesensev1.ListCalendarsRequest{
					OwnerId: ownerID,
					Limit:   limit,
					Offset:  offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsResponse, err error) {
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
			res, err := handler.ListCalendarService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}
