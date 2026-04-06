package db

import (
	"testing"
	"time"

	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func createRandomCalendar(t *testing.T) Calendar {
	owner := createRandomUser(t)
	start := time.Hour * 9

	arg := CreateCalendarParams{
		OwnerID:      owner.ID,
		Title:        utils.RandomString(10),
		StartTime:    int32(start),
		StopTime:     int32(start + (time.Hour * 8)),
		LiveAt:       time.Now(),
		ExpireAt:     time.Now().Add(time.Hour * 24),
		SlotDuration: 30,
	}

	calendar, err := testQueries.CreateCalendar(t.Context(), arg)
	require.NoError(t, err)
	require.NotEmpty(t, calendar)

	require.Equal(t, owner.ID, calendar.OwnerID)
	require.NotZero(t, calendar.ID)
	require.NotZero(t, calendar.CreatedAt)

	return calendar
}

func TestCreateCalendar(t *testing.T) {
	createRandomCalendar(t)
}

func TestGetCalendar(t *testing.T) {
	randomCalendar := createRandomCalendar(t)

	calendar, err := testQueries.GetCalendar(t.Context(), randomCalendar.ID)
	require.NoError(t, err)
	require.NotEmpty(t, calendar)

	require.Equal(t, randomCalendar.ID, calendar.ID)
	require.NotZero(t, calendar.CreatedAt)
}

func TestDeleteCalendar(t *testing.T) {
	randomCalendar := createRandomCalendar(t)

	err := testQueries.DeleteCalendar(t.Context(), randomCalendar.ID)
	require.NoError(t, err)

	calendar, err := testQueries.GetCalendar(t.Context(), randomCalendar.ID)
	require.Error(t, err)
	require.Empty(t, calendar)
}

func TestListCalendars(t *testing.T) {
	firstCalendar := createRandomCalendar(t)
	for i := 0; i < 10; i++ {
		createRandomCalendar(t)
	}

	arg := ListCalendarsParams{
		Limit:   5,
		Offset:  0,
		OwnerID: firstCalendar.OwnerID,
	}

	calendars, err := testQueries.ListCalendars(t.Context(), arg)
	require.NoError(t, err)
	require.Len(t, calendars, 1)

	for _, calendar := range calendars {
		require.NotEmpty(t, calendar)
	}
}

func TestUpdateCalendar(t *testing.T) {
	randomCalendar := createRandomCalendar(t)

	arg := UpdateCalendarParams{
		ID:      randomCalendar.ID,
		OwnerID: randomCalendar.OwnerID,
		Title:   randomCalendar.Title,
	}

	calendar, err := testQueries.UpdateCalendar(t.Context(), arg)
	require.NoError(t, err)
	require.NotEmpty(t, calendar)

	require.Equal(t, randomCalendar.ID, calendar.ID)
	require.Equal(t, arg.Title, calendar.Title)
	require.NotZero(t, calendar.UpdatedAt)
	require.WithinDuration(t, calendar.UpdatedAt.Time, time.Now(), time.Second)
}
