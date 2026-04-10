package calendars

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

func TestListCalendarsInRange(t *testing.T) {
	testCases := []struct {
		name    string
		builder func(store *mockdb.MockStore) *timesensev1.ListCalendarsInRangeRequest
		checker func(res *timesensev1.ListCalendarsInRangeResponse, err error)
	}{
		{
			name: "success_with_calendars",
			builder: func(store *mockdb.MockStore) *timesensev1.ListCalendarsInRangeRequest {
				calendars := randomCalendarList(3)
				ownerID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)
				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return(calendars, nil)

				return &timesensev1.ListCalendarsInRangeRequest{
					OwnerId:   ownerID,
					LiveAt:    timestamppb.New(liveAt),
					ExpireAt:  timestamppb.New(expireAt),
					StartTime: 540,
					StopTime:  1020,
					Limit:     limit,
					Offset:    offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsInRangeResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Len(t, res.Data.Data, 3)
				require.False(t, res.Data.Next)
			},
		},
		{
			name: "success_with_pagination",
			builder: func(store *mockdb.MockStore) *timesensev1.ListCalendarsInRangeRequest {
				// Need 12 items: 11 get returned (indices 0-10), 12th triggers next=true
				calendars := randomCalendarList(12)
				ownerID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)
				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return(calendars, nil)

				return &timesensev1.ListCalendarsInRangeRequest{
					OwnerId:   ownerID,
					LiveAt:    timestamppb.New(liveAt),
					ExpireAt:  timestamppb.New(expireAt),
					StartTime: 540,
					StopTime:  1020,
					Limit:     limit,
					Offset:    offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsInRangeResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Len(t, res.Data.Data, 10)
				require.True(t, res.Data.Next)
			},
		},
		{
			name: "success_empty_list",
			builder: func(store *mockdb.MockStore) *timesensev1.ListCalendarsInRangeRequest {
				ownerID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)
				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return([]db.Calendar{}, nil)

				return &timesensev1.ListCalendarsInRangeRequest{
					OwnerId:   ownerID,
					LiveAt:    timestamppb.New(liveAt),
					ExpireAt:  timestamppb.New(expireAt),
					StartTime: 540,
					StopTime:  1020,
					Limit:     limit,
					Offset:    offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsInRangeResponse, err error) {
				require.NoError(t, err)
				require.True(t, res.Success)
				require.NotNil(t, res.Data)
				require.Empty(t, res.Data.Data)
				require.False(t, res.Data.Next)
			},
		},
		{
			name: "internal_error",
			builder: func(store *mockdb.MockStore) *timesensev1.ListCalendarsInRangeRequest {
				ownerID := utils.RandomInt(1, 100)
				limit := int32(10)
				offset := int32(0)
				now := time.Now()
				liveAt := now.Add(24 * time.Hour)
				expireAt := now.Add(30 * 24 * time.Hour)

				store.EXPECT().ListCalendarsWithinRange(gomock.Any(), gomock.Any()).
					Return(nil, sql.ErrConnDone)

				return &timesensev1.ListCalendarsInRangeRequest{
					OwnerId:   ownerID,
					LiveAt:    timestamppb.New(liveAt),
					ExpireAt:  timestamppb.New(expireAt),
					StartTime: 540,
					StopTime:  1020,
					Limit:     limit,
					Offset:    offset,
				}
			},
			checker: func(res *timesensev1.ListCalendarsInRangeResponse, err error) {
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
			res, err := handler.ListCalendarsInRangeService(t.Context(), req)
			tc.checker(res, err)
		})
	}
}
