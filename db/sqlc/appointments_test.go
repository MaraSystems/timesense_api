package db

import (
	"testing"
	"time"

	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func createRandomAppointment(t *testing.T, calendarID int64) Appointment {
	booker := createRandomUser(t)
	if calendarID == 0 {
		calendar := createRandomCalendar(t)
		calendarID = calendar.ID
	}

	now := time.Now().UTC().Truncate(time.Hour)
	arg := CreateAppointmentParams{
		CalendarID: calendarID,
		BookerID:   booker.ID,
		Title:      utils.RandomString(10),
		StartTime:  540, // 9:00 AM in minutes
		StopTime:   600, // 10:00 AM in minutes
		Days:       []int32{1, 2, 3, 4, 5},
		Recurrence: RecurrenceTypeWeekly,
		LiveAt:     now,
		ExpireAt:   now.Add(24 * time.Hour),
	}

	appointment, err := testQueries.CreateAppointment(t.Context(), arg)
	require.NoError(t, err)
	require.NotEmpty(t, appointment)

	require.Equal(t, calendarID, appointment.CalendarID)
	require.Equal(t, booker.ID, appointment.BookerID)
	require.Equal(t, arg.Title, appointment.Title)
	require.Equal(t, arg.StartTime, appointment.StartTime)
	require.Equal(t, arg.StopTime, appointment.StopTime)
	require.Equal(t, arg.Days, appointment.Days)
	require.Equal(t, arg.Recurrence, appointment.Recurrence)
	require.NotZero(t, appointment.ID)
	require.NotZero(t, appointment.CreatedAt)

	return appointment
}

func TestCreateAppointment(t *testing.T) {
	createRandomAppointment(t, 0)
}

func TestGetAppointment(t *testing.T) {
	randomAppointment := createRandomAppointment(t, 0)

	appointment, err := testQueries.GetAppointment(t.Context(), randomAppointment.ID)
	require.NoError(t, err)
	require.NotEmpty(t, appointment)

	require.Equal(t, randomAppointment.ID, appointment.ID)
	require.Equal(t, randomAppointment.CalendarID, appointment.CalendarID)
	require.Equal(t, randomAppointment.BookerID, appointment.BookerID)
	require.NotZero(t, appointment.CreatedAt)
}

func TestDeleteAppointment(t *testing.T) {
	randomAppointment := createRandomAppointment(t, 0)

	err := testQueries.DeleteAppointment(t.Context(), randomAppointment.ID)
	require.NoError(t, err)

	appointment, err := testQueries.GetAppointment(t.Context(), randomAppointment.ID)
	require.Error(t, err)
	require.Empty(t, appointment)
}

func TestListAppointments(t *testing.T) {
	// Create multiple appointments with the same calendar
	calendar := createRandomCalendar(t)
	for i := 0; i < 5; i++ {
		createRandomAppointment(t, calendar.ID)
	}

	// Test pagination by listing calendar appointments
	appointments, err := testQueries.ListCalendarAppointments(t.Context(), calendar.ID)
	require.NoError(t, err)
	require.Len(t, appointments, 5)

	for _, appointment := range appointments {
		require.NotEmpty(t, appointment)
		require.Equal(t, calendar.ID, appointment.CalendarID)
	}
}

func TestListCalendarAppointments(t *testing.T) {
	firstAppointment := createRandomAppointment(t, 0)
	for i := 0; i < 10; i++ {
		createRandomAppointment(t, firstAppointment.CalendarID)
	}

	appointments, err := testQueries.ListCalendarAppointments(t.Context(), firstAppointment.CalendarID)
	require.NoError(t, err)
	require.Len(t, appointments, 11)

	for _, appointment := range appointments {
		require.NotEmpty(t, appointment)
	}

}

func TestUpdateAppointment(t *testing.T) {
	randomAppointment := createRandomAppointment(t, 0)
	newTitle := utils.RandomString(15)
	newDays := []int32{1, 3, 5}

	arg := UpdateAppointmentParams{
		ID:         randomAppointment.ID,
		Title:      newTitle,
		StartTime:  randomAppointment.StartTime,
		StopTime:   randomAppointment.StopTime,
		Days:       newDays,
		Recurrence: RecurrenceTypeMonthly,
		LiveAt:     randomAppointment.LiveAt,
		ExpireAt:   randomAppointment.ExpireAt,
	}

	appointment, err := testQueries.UpdateAppointment(t.Context(), arg)
	require.NoError(t, err)
	require.NotEmpty(t, appointment)

	require.Equal(t, randomAppointment.ID, appointment.ID)
	require.Equal(t, newTitle, appointment.Title)
	require.Equal(t, newDays, appointment.Days)
	require.Equal(t, RecurrenceTypeMonthly, appointment.Recurrence)
	require.NotZero(t, appointment.UpdatedAt)
	require.WithinDuration(t, appointment.UpdatedAt.Time, time.Now(), time.Second)
}
