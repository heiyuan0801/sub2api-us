package sharedgroups

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestGroupIdentityAndMessageValidation(t *testing.T) {
	require.Equal(t, "user_42", publicName("person@example.org", 42))
	require.Equal(t, "Avery", publicName(" Avery ", 42))
	for _, avatar := range []string{"https://example.org/tracker", "file:///private", "abc", "<img>"} {
		p := Profile{Name: "Ada", Avatar: avatar}
		require.False(t, p.clean())
	}
	p := Profile{Name: "Ada", Avatar: "🐱", Color: "#a0B2cc"}
	require.True(t, p.clean())
	for _, message := range []Send{
		{ClientID: "1", Kind: "system", Text: "test"},
		{ClientID: "2", Kind: "human", Text: "test", Bot: uuid.NewString()},
		{ClientID: "3", Kind: "companion", Text: "test"},
		{ClientID: "4", Kind: "human", Text: strings.Repeat("x", 8001)},
		{ClientID: "5", Kind: "human", Text: "  "},
	} {
		require.False(t, message.clean())
	}
	ordinary := Send{ClientID: "human-1", Kind: "human", Text: "@Other's AI"}
	require.True(t, ordinary.clean())
	require.Equal(t, "human", ordinary.Kind)
	_, err := inviteDigest("not-a-token")
	require.ErrorIs(t, err, ErrInvite)
	raw, err := json.Marshal(Detail{Summary: Summary{Owner: 9007199254740993}, Companions: []Companion{{Owner: 4}}})
	require.NoError(t, err)
	require.Contains(t, string(raw), `"owner_user_id":"9007199254740993"`)
	for _, field := range []string{"email", "balance", "local_bot_id", "token_hash"} {
		require.NotContains(t, string(raw), field)
	}
}

func TestCompanionOwnershipIsCheckedBeforeWritingOrLookingUpReceipts(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	group, bot := uuid.NewString(), uuid.NewString()
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id FROM users").WithArgs(int64(42)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
	mock.ExpectQuery("SELECT owner_user_id,next_seq,revision").WithArgs(group).WillReturnRows(sqlmock.NewRows([]string{"owner", "seq", "revision"}).AddRow(42, 0, 1))
	mock.ExpectQuery("SELECT joined_seq").WithArgs(group, int64(42)).WillReturnRows(sqlmock.NewRows([]string{"joined_seq"}).AddRow(0))
	mock.ExpectQuery("SELECT EXISTS.*owner_user_id=.*removed_at IS NULL").WithArgs(group, bot, int64(42)).WillReturnRows(sqlmock.NewRows([]string{"owned"}).AddRow(false))
	mock.ExpectRollback()
	_, err = New(db).Post(context.Background(), 42, group, Send{ClientID: "r1", Kind: "companion", Bot: bot, Text: "forged"})
	require.ErrorIs(t, err, ErrDenied)
	require.NoError(t, mock.ExpectationsWereMet())
}
