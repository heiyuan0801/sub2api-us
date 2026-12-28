//go:build unit

package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestDetectSuspiciousSelfInvite_SameIPAsInviter(t *testing.T) {
	repo, mock := newMockAffiliateRepo(t)
	mock.ExpectQuery(`SELECT raw_ip FROM user_registration_ips WHERE user_id = \$1`).
		WithArgs(int64(2543)).
		WillReturnRows(sqlmock.NewRows([]string{"raw_ip"}).AddRow("103.151.173.206"))

	suspicious, reason := repo.DetectSuspiciousSelfInvite(context.Background(), 2543, 2544, "103.151.173.206")
	require.True(t, suspicious)
	require.Equal(t, "same_ip_as_inviter", reason)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDetectSuspiciousSelfInvite_SameSubnetAsInviter(t *testing.T) {
	repo, mock := newMockAffiliateRepo(t)
	mock.ExpectQuery(`SELECT raw_ip FROM user_registration_ips WHERE user_id = \$1`).
		WithArgs(int64(2543)).
		WillReturnRows(sqlmock.NewRows([]string{"raw_ip"}).AddRow("103.151.173.206"))

	suspicious, reason := repo.DetectSuspiciousSelfInvite(context.Background(), 2543, 2546, "103.151.173.209")
	require.True(t, suspicious)
	require.Equal(t, "same_subnet_as_inviter", reason)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDetectSuspiciousSelfInvite_SameIPRepeatRegistration_FromIPTable(t *testing.T) {
	repo, mock := newMockAffiliateRepo(t)
	mock.ExpectQuery(`SELECT raw_ip FROM user_registration_ips WHERE user_id = \$1`).
		WithArgs(int64(2463)).
		WillReturnRows(sqlmock.NewRows([]string{"raw_ip"}).AddRow("104.28.162.170"))
	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_ips`).
		WithArgs(int64(2513), "61.124.1.167").
		WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))

	suspicious, reason := repo.DetectSuspiciousSelfInvite(context.Background(), 2463, 2513, "61.124.1.167")
	require.True(t, suspicious)
	require.Equal(t, "same_ip_repeat_registration", reason)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDetectSuspiciousSelfInvite_SameIPRepeatRegistration_FromAttributionFallback(t *testing.T) {
	repo, mock := newMockAffiliateRepo(t)
	mock.ExpectQuery(`SELECT raw_ip FROM user_registration_ips WHERE user_id = \$1`).
		WithArgs(int64(2502)).
		WillReturnRows(sqlmock.NewRows([]string{"raw_ip"}).AddRow("1.2.3.4"))
	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_ips`).
		WithArgs(int64(2574), "2406:da18:16f5:1e00::/64").
		WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_attributions a`).
		WithArgs(int64(2574), "2406:da18:16f5:1e00:8130:5fa2:b33b:233a").
		WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))

	suspicious, reason := repo.DetectSuspiciousSelfInvite(context.Background(), 2502, 2574, "2406:da18:16f5:1e00:8130:5fa2:b33b:233a")
	require.True(t, suspicious)
	require.Equal(t, "same_ip_repeat_registration", reason)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDetectSuspiciousSelfInvite_SameSubnetInviteBurst_BlocksSecondInvitee(t *testing.T) {
	repo, mock := newMockAffiliateRepo(t)
	mock.ExpectQuery(`SELECT raw_ip FROM user_registration_ips WHERE user_id = \$1`).
		WithArgs(int64(2463)).
		WillReturnRows(sqlmock.NewRows([]string{"raw_ip"}).AddRow("104.28.162.170"))
	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_ips`).
		WithArgs(int64(2548), "103.151.173.95").
		WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_attributions a`).
		WithArgs(int64(2548), "103.151.173.95").
		WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery(`SELECT COUNT\(DISTINCT ua\.user_id\)`).
		WithArgs(int64(2463), int64(2548), "103.151.173.95", "103.151.173.0/24").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	suspicious, reason := repo.DetectSuspiciousSelfInvite(context.Background(), 2463, 2548, "103.151.173.95")
	require.True(t, suspicious)
	require.Equal(t, "same_subnet_invite_burst", reason)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDetectSuspiciousSelfInvite_CleanDistinctIP(t *testing.T) {
	repo, mock := newMockAffiliateRepo(t)
	mock.ExpectQuery(`SELECT raw_ip FROM user_registration_ips WHERE user_id = \$1`).
		WithArgs(int64(2420)).
		WillReturnRows(sqlmock.NewRows([]string{"raw_ip"}).AddRow("149.28.198.169"))
	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_ips`).
		WithArgs(int64(2453), "43.133.162.141").
		WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_attributions a`).
		WithArgs(int64(2453), "43.133.162.141").
		WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery(`SELECT COUNT\(DISTINCT ua\.user_id\)`).
		WithArgs(int64(2420), int64(2453), "43.133.162.141", "43.133.162.0/24").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT a\.registration_ip\s+FROM user_affiliates ua`).
		WithArgs(int64(2420), int64(2453)).
		WillReturnRows(sqlmock.NewRows([]string{"registration_ip"}).AddRow("8.8.8.8"))

	suspicious, reason := repo.DetectSuspiciousSelfInvite(context.Background(), 2420, 2453, "43.133.162.141")
	require.False(t, suspicious)
	require.Empty(t, reason)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDetectSuspiciousSelfInvite_SameDeviceAsInviter(t *testing.T) {
	repo, mock := newMockAffiliateRepo(t)
	didHash := service.HashRegistrationDeviceID("device-cookie-12345678")
	ctx := service.WithRegistrationDeviceSignals(context.Background(), service.RegistrationDeviceSignals{
		DeviceIDHash: didHash,
	})

	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_ips\s+WHERE user_id = \$1\s+AND device_id_hash = \$2`).
		WithArgs(int64(2463), didHash).
		WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))

	suspicious, reason := repo.DetectSuspiciousSelfInvite(ctx, 2463, 2511, "")
	require.True(t, suspicious)
	require.Equal(t, "same_device_as_inviter", reason)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDetectSuspiciousSelfInvite_SameDeviceRepeatRegistration_AcrossProxyIPs(t *testing.T) {
	repo, mock := newMockAffiliateRepo(t)
	didHash := service.HashRegistrationDeviceID("device-cookie-abcdef12")
	ctx := service.WithRegistrationDeviceSignals(context.Background(), service.RegistrationDeviceSignals{
		DeviceIDHash: didHash,
	})

	// Different proxy IP passes IP checks, then device ID check catches repeat registration.
	mock.ExpectQuery(`SELECT raw_ip FROM user_registration_ips WHERE user_id = \$1`).
		WithArgs(int64(2463)).
		WillReturnRows(sqlmock.NewRows([]string{"raw_ip"}).AddRow("104.28.162.170"))
	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_ips`).
		WithArgs(int64(2516), "119.236.162.164").
		WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_attributions a`).
		WithArgs(int64(2516), "119.236.162.164").
		WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery(`SELECT COUNT\(DISTINCT ua\.user_id\)`).
		WithArgs(int64(2463), int64(2516), "119.236.162.164", "119.236.162.0/24").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT a\.registration_ip\s+FROM user_affiliates ua`).
		WithArgs(int64(2463), int64(2516)).
		WillReturnRows(sqlmock.NewRows([]string{"registration_ip"}))
	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_ips\s+WHERE user_id = \$1\s+AND device_id_hash = \$2`).
		WithArgs(int64(2463), didHash).
		WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_ips\s+WHERE user_id <> \$1\s+AND device_id_hash = \$2`).
		WithArgs(int64(2516), didHash).
		WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))

	suspicious, reason := repo.DetectSuspiciousSelfInvite(ctx, 2463, 2516, "119.236.162.164")
	require.True(t, suspicious)
	require.Equal(t, "same_device_repeat_registration", reason)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDetectSuspiciousSelfInvite_SameHardwareFingerprint_IncognitoAndRotatedIP(t *testing.T) {
	repo, mock := newMockAffiliateRepo(t)
	fpHash := service.HashRegistrationDeviceFingerprint("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	ctx := service.WithRegistrationDeviceSignals(context.Background(), service.RegistrationDeviceSignals{
		DeviceFPHash: fpHash,
	})

	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_ips\s+WHERE user_id = \$1\s+AND device_fp_hash = \$2`).
		WithArgs(int64(2463), fpHash).
		WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_ips\s+WHERE user_id <> \$1\s+AND device_fp_hash = \$2`).
		WithArgs(int64(2540), fpHash).
		WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))

	suspicious, reason := repo.DetectSuspiciousSelfInvite(ctx, 2463, 2540, "")
	require.True(t, suspicious)
	require.Equal(t, "same_fingerprint_repeat_registration", reason)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDetectSuspiciousSelfInvite_SameHardwareFingerprint_InviteBurstIn7Days(t *testing.T) {
	repo, mock := newMockAffiliateRepo(t)
	fpHash := service.HashRegistrationDeviceFingerprint("fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210")
	ctx := service.WithRegistrationDeviceSignals(context.Background(), service.RegistrationDeviceSignals{
		DeviceFPHash: fpHash,
	})

	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_ips\s+WHERE user_id = \$1\s+AND device_fp_hash = \$2`).
		WithArgs(int64(2463), fpHash).
		WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery(`SELECT 1\s+FROM user_registration_ips\s+WHERE user_id <> \$1\s+AND device_fp_hash = \$2`).
		WithArgs(int64(2541), fpHash).
		WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery(`SELECT COUNT\(DISTINCT ua\.user_id\)\s+FROM user_affiliates ua`).
		WithArgs(int64(2463), int64(2541), fpHash).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	suspicious, reason := repo.DetectSuspiciousSelfInvite(ctx, 2463, 2541, "")
	require.True(t, suspicious)
	require.Equal(t, "same_fingerprint_invite_burst", reason)
	require.NoError(t, mock.ExpectationsWereMet())
}
