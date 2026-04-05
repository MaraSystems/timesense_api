package db

import (
	"testing"

	"github.com/MaraSystems/timesense/utils"
	"github.com/go-openapi/testify/v2/require"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func createRandomUser(t *testing.T) User {
	email := utils.RandomEmail()
	user, err := testQueries.CreateUser(t.Context(), email)
	require.NoError(t, err)
	require.NotEmpty(t, user)

	require.Equal(t, email, user.Email)
	require.NotZero(t, user.ID)
	require.NotZero(t, user.CreatedAt)

	return user
}

func TestCreateUser(t *testing.T) {
	createRandomUser(t)
}

func TestGetUserById(t *testing.T) {
	randomUser := createRandomUser(t)

	user, err := testQueries.GetUserById(t.Context(), randomUser.ID)
	require.NoError(t, err)
	require.NotEmpty(t, user)

	require.Equal(t, randomUser.Email, user.Email)
	require.NotZero(t, user.ID)
	require.NotZero(t, user.CreatedAt)
}

func TestGetUserByEmail(t *testing.T) {
	randomUser := createRandomUser(t)

	user, err := testQueries.GetUserByEmail(t.Context(), randomUser.Email)
	require.NoError(t, err)
	require.NotEmpty(t, user)

	require.Equal(t, randomUser.Email, user.Email)
	require.NotZero(t, user.ID)
	require.NotZero(t, user.CreatedAt)
}
