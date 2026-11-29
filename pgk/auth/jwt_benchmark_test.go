package auth

import (
	"testing"

	"github.com/Tuan200596/user-management-api/internal/db/sqlc"
	"github.com/google/uuid"
)

func newBenchmarkToken(
	b *testing.B,
) (*JWTService, string) {
	b.Helper()

	service := newTestJWTService()

	user := sqlc.User{
		UserUuid: uuid.MustParse(
			"550e8400-e29b-41d4-a716-446655440000",
		),
		UserEmail:  "benchmark@example.com",
		UserStatus: 1,
		UserLevel:  3,
	}

	token, err := service.GenerateAccessToken(user)
	if err != nil {
		b.Fatalf("generate token: %v", err)
	}

	return service, token
}

func BenchmarkJWTDoubleParsing(b *testing.B) {
	service, token := newBenchmarkToken(b)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		// Simulate the previous middleware flow.
		if _, _, err := service.ParseToken(token); err != nil {
			b.Fatal(err)
		}

		// This method parses the token again.
		if _, err := service.DecryptAccessTokenPayload(token); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkJWTSingleParsing(b *testing.B) {
	service, token := newBenchmarkToken(b)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, _, err := service.ParseAccessToken(token); err != nil {
			b.Fatal(err)
		}
	}
}
