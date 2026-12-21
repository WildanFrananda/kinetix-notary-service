package anchoring_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/WildanFrananda/kinetix-notary-service/internal/anchoring"
	"github.com/WildanFrananda/kinetix-notary-service/internal/keccak"
	"github.com/WildanFrananda/kinetix-notary-service/internal/notary"
	"github.com/WildanFrananda/kinetix-notary-service/tests/notarytest"
)

type blockingSaveStore struct {
	notary.EpochStore
	onSave func()
}

func (s *blockingSaveStore) SaveBuilt(
	ctx context.Context,
	lease notary.Lease,
	ledger notary.LedgerIdentity,
	plan notary.EpochPlan,
) (notary.EpochRecord, error) {
	if s.onSave != nil {
		s.onSave()
	}

	return s.EpochStore.SaveBuilt(ctx, lease, ledger, plan)
}

func TestTheAnchoringRunnerStaysAliveWhileProvingWithinBudget(t *testing.T) {
	r, prover := newConfidentialRig(t)

	inProve := make(chan struct{})
	releaseProve := make(chan struct{})
	prover.During = func() {
		close(inProve)
		<-releaseProve
	}

	runner := anchoring.NewRunner(
		r.anchorer,
		15*time.Second,
		r.clock,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	alive, _ := runner.Alive()
	require.False(t, alive, "alive before it ever ran")

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		runner.Run(ctx)
		close(done)
	}()

	<-inProve
	r.advanceClock(3 * time.Minute)

	alive, since := runner.Alive()
	require.True(t, alive)
	require.Equal(t, 3*time.Minute, since)

	r.advanceClock(8 * time.Minute)

	alive, since = runner.Alive()
	require.False(t, alive)
	require.Equal(t, 11*time.Minute, since)

	cancel()
	close(releaseProve)
	<-done

	alive, since = runner.Alive()
	require.True(t, alive)
	require.Zero(t, since)
	require.Equal(t, notary.StateBuilt, r.state(t, 0))

	r.advanceClock(2 * time.Minute)

	alive, _ = runner.Alive()
	require.False(t, alive)
}

func TestTheAnchoringRunnerStaysAliveBetweenProofAndTickCompletion(t *testing.T) {
	r, prover := newConfidentialRig(t)
	prover.During = func() { r.advanceClock(3 * time.Minute) }

	inSave := make(chan struct{})
	releaseSave := make(chan struct{})
	store := &blockingSaveStore{
		EpochStore: r.store,
		onSave: func() {
			close(inSave)
			<-releaseSave
		},
	}

	r.anchorer = anchoring.NewAnchorer(
		keccak.NewScheme(),
		&notarytest.Salts{Seed: 7},
		&notarytest.Secrets{Seed: 7},
		r.source,
		store,
		r.chain,
		anchoring.Quorum{Council: r.council, Watch: r.watch, Signer: r.signer, Scheme: keccak.NewScheme()},
		r.observer,
		r.clock,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		r.policy,
		r.two,
	)

	runner := anchoring.NewRunner(
		r.anchorer,
		15*time.Second,
		r.clock,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		runner.Run(ctx)
		close(done)
	}()

	<-inSave
	r.advanceClock(30 * time.Second)

	alive, since := runner.Alive()
	require.True(t, alive)
	require.Equal(t, 30*time.Second, since)

	r.advanceClock(2 * time.Minute)

	alive, _ = runner.Alive()
	require.False(t, alive)

	cancel()
	close(releaseSave)
	<-done
}
