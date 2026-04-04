package db

import (
	"database/sql"
	"testing"
	"time"

	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func createRandomAppointment(t *testing.T) Appointment {
	owner := createRandomUser(t)
	booker := createRandomUser(t)

	arg := CreateAppointmentParams{
		OwnerID:  sql.NullInt64{Int64: owner.ID, Valid: true},
		BookerID: sql.NullInt64{Int64: booker.ID, Valid: true},
		Title:    utils.RandomString(10),
		StartAt:  time.Now(),
		StopAt:   utils.RandomTime(time.Now(), time.Now().Add(time.Hour)),
	}

	appointment, err := testQueries.CreateAppointment(t.Context(), arg)
	require.NoError(t, err)
	require.NotEmpty(t, appointment)

	require.Equal(t, owner.ID, appointment.OwnerID.Int64)
	require.Equal(t, booker.ID, appointment.BookerID.Int64)
	require.NotZero(t, appointment.ID)
	require.NotZero(t, appointment.CreatedAt)

	return appointment
}

func TestCreateAppointment(t *testing.T) {
	createRandomAppointment(t)
}

func TestGetAppointment(t *testing.T) {
	randomAppointment := createRandomAppointment(t)

	appointment, err := testQueries.GetAppointment(t.Context(), randomAppointment.ID)
	require.NoError(t, err)
	require.NotEmpty(t, appointment)

	require.Equal(t, randomAppointment.ID, appointment.ID)
	require.NotZero(t, appointment.CreatedAt)
}

func TestDeleteAppointment(t *testing.T) {
	randomAppointment := createRandomAppointment(t)

	err := testQueries.DeleteAppointment(t.Context(), randomAppointment.ID)
	require.NoError(t, err)

	appointment, err := testQueries.GetAppointment(t.Context(), randomAppointment.ID)
	require.Error(t, err)
	require.Empty(t, appointment)
}

func TestListAppointments(t *testing.T) {
	firstAppointment := createRandomAppointment(t)
	for i := 0; i < 10; i++ {
		createRandomAppointment(t)
	}

	arg := ListAppointmentsParams{
		Limit:   5,
		Offset:  0,
		OwnerID: firstAppointment.OwnerID,
	}

	appointments, err := testQueries.ListAppointments(t.Context(), arg)
	require.NoError(t, err)
	require.Len(t, appointments, 1)

	for _, appointment := range appointments {
		require.NotEmpty(t, appointment)
	}
}

func TestUpdateAppointment(t *testing.T) {
	randomAppointment := createRandomAppointment(t)

	arg := UpdateAppointmentParams{
		ID:    randomAppointment.ID,
		Title: randomAppointment.Title,
	}

	appointment, err := testQueries.UpdateAppointment(t.Context(), arg)
	require.NoError(t, err)
	require.NotEmpty(t, appointment)

	require.Equal(t, randomAppointment.ID, appointment.ID)
	require.Equal(t, arg.Title, appointment.Title)
	require.NotZero(t, appointment.UpdatedAt)
	require.WithinDuration(t, appointment.UpdatedAt.Time, time.Now(), time.Second)
}
