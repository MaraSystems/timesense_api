package utils

import (
	"math/rand"
	"time"
)

// RandomString generates a random alphanumeric string of the specified length.
func RandomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, n)
	for i := range result {
		result[i] = letters[rand.Intn(len(letters))]
	}
	return string(result)
}

// RandomEmail generates a random email address for testing purposes.
func RandomEmail() string {
	return RandomString(10) + "@example.com"
}

// RandomTime generates a random time between the start and end times.
func RandomTime(start, end time.Time) time.Time {
	duration := end.Sub(start)
	randomDuration := time.Duration(rand.Int63n(int64(duration)))
	return start.Add(randomDuration)
}

// RandomInt generates a random integer between min and max inclusive.
func RandomInt(min, max int64) int64 {
	return min + rand.Int63n(max-min+1)
}
