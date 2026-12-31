//go:build integration

package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	sg "github.com/Wei-Shaw/sub2api/internal/sharedgroups"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func sharedUser(t *testing.T, name string) int64 {
	t.Helper()
	return mustCreateUser(t, testEntClient(t), &service.User{Username: name, Email: uuid.NewString() + "@example.test"}).ID
}

func TestSharedGroupAccessAndLifecycle(t *testing.T) {
	ctx := context.Background()
	s := sg.New(integrationDB)
	a, b, c := sharedUser(t, "Alex"), sharedUser(t, "private@example.test"), sharedUser(t, "Charlie")
	id, err := s.Create(ctx, a, "Project")
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = integrationDB.Exec("DELETE FROM openmo_shared_groups WHERE id=$1", id) })
	_, err = s.Post(ctx, a, id, sg.Send{ClientID: "before", Kind: "human", Text: "prior history"})
	require.NoError(t, err)
	_, err = s.Detail(ctx, b, id)
	require.ErrorIs(t, err, sg.ErrMissing)
	inv, err := s.Invite(ctx, a, id, 0, 0)
	require.NoError(t, err)
	token := strings.TrimPrefix(inv.URL, "https://openmo.dev/g#")
	require.Len(t, token, 43)
	preview, err := s.Preview(ctx, b, token)
	require.NoError(t, err)
	require.Equal(t, "Alex", preview.OwnerName)
	require.False(t, preview.Joined)
	var stored string
	require.NoError(t, integrationDB.QueryRow("SELECT token_hash FROM openmo_shared_group_invites WHERE id=$1", inv.ID).Scan(&stored))
	require.Len(t, stored, 64)
	require.NotContains(t, stored, token)
	for i := 0; i < 2; i++ {
		joined, err := s.Accept(ctx, b, token)
		require.NoError(t, err)
		require.Equal(t, id, joined)
	}
	_, err = s.Accept(ctx, c, token)
	require.ErrorIs(t, err, sg.ErrInvite)
	page, err := s.Messages(ctx, b, id, nil, nil, 50)
	require.NoError(t, err)
	require.Empty(t, page.Messages)
	_, err = s.Invite(ctx, b, id, 1, 1)
	require.ErrorIs(t, err, sg.ErrDenied)
	bot, err := s.AddCompanion(ctx, b, id, "local-private", sg.Profile{Name: "Ada", Avatar: "🐱"})
	require.NoError(t, err)
	detail, err := s.Detail(ctx, a, id)
	require.NoError(t, err)
	require.False(t, detail.Companions[0].Owned)
	require.Equal(t, "prior history", detail.Last)
	own, err := s.Detail(ctx, b, id)
	require.NoError(t, err)
	require.Empty(t, own.Last)
	require.True(t, own.Companions[0].Owned)
	require.Equal(t, "local-private", own.Companions[0].LocalID)
	for _, v := range []any{preview, detail} {
		data, err := json.Marshal(v)
		require.NoError(t, err)
		for _, secret := range []string{"private@example.test", "local-private", "local_bot_id", "token_hash", "balance", "email"} {
			require.NotContains(t, string(data), secret)
		}
	}
	reply := sg.Send{ClientID: "bot-1", Kind: "companion", Bot: bot, Text: "My reply"}
	_, err = s.Post(ctx, a, id, reply)
	require.ErrorIs(t, err, sg.ErrDenied)
	require.ErrorIs(t, s.EditCompanion(ctx, a, id, bot, sg.Profile{Name: "Pretend"}), sg.ErrDenied)
	mention, err := s.Post(ctx, a, id, sg.Send{Kind: "human", ClientID: "mention", Text: "@Ada please answer"})
	require.NoError(t, err)
	require.Equal(t, "human", mention.Kind)
	page, err = s.Messages(ctx, b, id, nil, nil, 50)
	require.NoError(t, err)
	require.Len(t, page.Messages, 1)
	require.Empty(t, page.Messages[0].Bot)
	sent, err := s.Post(ctx, b, id, reply)
	require.NoError(t, err)
	require.Equal(t, b, sent.Sender)
	require.Equal(t, bot, sent.Bot)
	require.NoError(t, s.Read(ctx, b, id, sent.Seq))
	require.NoError(t, s.Read(ctx, b, id, 1))
	updated, err := s.Detail(ctx, b, id)
	require.NoError(t, err)
	require.Equal(t, sent.Seq, updated.Read)
	require.Zero(t, updated.Unread)
	require.ErrorIs(t, s.Rename(ctx, b, id, "New", detail.Revision), sg.ErrDenied)
	require.NoError(t, s.Rename(ctx, a, id, "New", detail.Revision))
	require.ErrorIs(t, s.Rename(ctx, a, id, "Old", detail.Revision), sg.ErrConflict)
	stillActive, err := s.Invite(ctx, a, id, 3, 10)
	require.NoError(t, err)
	invitations, err := s.Invites(ctx, a, id)
	require.NoError(t, err)
	require.Len(t, invitations, 1)
	require.Empty(t, invitations[0].URL)
	require.NoError(t, s.RemoveMember(ctx, a, id, b))
	_, err = s.Accept(ctx, b, strings.TrimPrefix(stillActive.URL, "https://openmo.dev/g#"))
	require.ErrorIs(t, err, sg.ErrInvite)
	require.NoError(t, s.Revoke(ctx, a, id, stillActive.ID))
	_, err = s.Accept(ctx, c, strings.TrimPrefix(stillActive.URL, "https://openmo.dev/g#"))
	require.ErrorIs(t, err, sg.ErrInvite)
	expired, err := s.Invite(ctx, a, id, 1, 1)
	require.NoError(t, err)
	_, err = integrationDB.Exec("UPDATE openmo_shared_group_invites SET expires_at=now()-interval '1 day' WHERE id=$1", expired.ID)
	require.NoError(t, err)
	_, err = s.Accept(ctx, c, strings.TrimPrefix(expired.URL, "https://openmo.dev/g#"))
	require.ErrorIs(t, err, sg.ErrInvite)
	_, err = s.Messages(ctx, b, id, nil, nil, 10)
	require.ErrorIs(t, err, sg.ErrMissing)
	_, err = s.Post(ctx, b, id, reply)
	require.ErrorIs(t, err, sg.ErrDenied)
	_, err = s.AddCompanion(ctx, b, id, "local-private", sg.Profile{Name: "Ada"})
	require.ErrorIs(t, err, sg.ErrDenied)
	require.ErrorIs(t, s.RemoveMember(ctx, a, id, a), sg.ErrDenied)
	require.NoError(t, s.Dissolve(ctx, a, id))
	_, err = s.Messages(ctx, a, id, nil, nil, 10)
	require.ErrorIs(t, err, sg.ErrMissing)
	_, err = s.AddCompanion(ctx, a, id, "bot", sg.Profile{Name: "Ada"})
	require.ErrorIs(t, err, sg.ErrMissing)
}

func TestSharedGroupParallelMessagesAndPagination(t *testing.T) {
	ctx := context.Background()
	s := sg.New(integrationDB)
	a := sharedUser(t, "Author")
	id, err := s.Create(ctx, a, "Ordering")
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = integrationDB.Exec("DELETE FROM openmo_shared_groups WHERE id=$1", id) })
	const count = 12
	var wg sync.WaitGroup
	var messages [count * 2]sg.Message
	var errors [count * 2]error
	for i := range messages {
		wg.Add(1)
		go func() {
			defer wg.Done()
			input := sg.Send{ClientID: fmt.Sprintf("id-%d", i%count), Kind: "human", Text: fmt.Sprint(i % count)}
			messages[i], errors[i] = s.Post(ctx, a, id, input)
		}()
	}
	wg.Wait()
	for i, err := range errors {
		require.NoError(t, err)
		require.Equal(t, messages[i%count].ID, messages[i].ID)
	}
	_, err = s.Post(ctx, a, id, sg.Send{Kind: "human", ClientID: "id-0", Text: "modified"})
	require.ErrorIs(t, err, sg.ErrConflict)
	var after int64
	for {
		p, err := s.Messages(ctx, a, id, &after, nil, 5)
		require.NoError(t, err)
		for _, m := range p.Messages {
			after++
			require.Equal(t, after, m.Seq)
		}
		if !p.More {
			break
		}
		require.NotEmpty(t, p.Messages)
	}
	require.Equal(t, int64(count), after)
	before := int64(count + 1)
	for {
		p, err := s.Messages(ctx, a, id, nil, &before, 5)
		require.NoError(t, err)
		for i := len(p.Messages) - 1; i >= 0; i-- {
			before--
			require.Equal(t, before, p.Messages[i].Seq)
		}
		if !p.More {
			break
		}
		require.NotEmpty(t, p.Messages)
	}
	require.Equal(t, int64(1), before)
}

func TestSharedGroupCapacityExitAndDeletion(t *testing.T) {
	ctx := context.Background()
	s := sg.New(integrationDB)
	a, b := sharedUser(t, "Host"), sharedUser(t, "Member")
	id, err := s.Create(ctx, a, "Capacity")
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = integrationDB.Exec("DELETE FROM openmo_shared_groups WHERE id=$1", id) })
	invite, err := s.Invite(ctx, a, id, 1, 90)
	require.NoError(t, err)
	token := strings.TrimPrefix(invite.URL, "https://openmo.dev/g#")
	_, err = s.Accept(ctx, b, token)
	require.NoError(t, err)
	for i := 0; i < 5; i++ {
		_, err = s.AddCompanion(ctx, b, id, fmt.Sprintf("local-%d", i), sg.Profile{Name: "Helper"})
		require.NoError(t, err)
	}
	_, err = s.AddCompanion(ctx, b, id, "six", sg.Profile{Name: "Extra"})
	require.ErrorIs(t, err, sg.ErrLimit)
	require.NoError(t, s.RemoveMember(ctx, b, id, b))
	detail, err := s.Detail(ctx, a, id)
	require.NoError(t, err)
	require.Empty(t, detail.Companions)
	for range 49 {
		_, err = s.Accept(ctx, sharedUser(t, "Visitor"), token)
		require.NoError(t, err)
	}
	_, err = s.Accept(ctx, b, token)
	require.ErrorIs(t, err, sg.ErrLimit)
	tx, err := testEntClient(t).Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	require.NoError(t, sg.CleanupUserOnDeletion(ctx, tx.Client().Driver(), a))
	require.NoError(t, tx.Commit())
	_, err = s.Detail(ctx, a, id)
	require.ErrorIs(t, err, sg.ErrMissing)
	_, err = s.Preview(ctx, b, token)
	require.ErrorIs(t, err, sg.ErrInvite)
}
