package feishu

import (
	"context"
	"testing"

	"github.com/chenhg5/cc-connect/core"
)

func TestReactionStageDefaults(t *testing.T) {
	p, err := newPlatform("feishu", "https://open.feishu.cn", map[string]any{
		"app_id":     "cli_test",
		"app_secret": "secret",
	})
	if err != nil {
		t.Fatalf("newPlatform: %v", err)
	}
	base := unwrapPlatform(p)
	if base.ackEmoji != "Get" {
		t.Fatalf("ackEmoji = %q, want Get", base.ackEmoji)
	}
	if base.reactionEmoji != "OnIt" {
		t.Fatalf("reactionEmoji = %q, want OnIt", base.reactionEmoji)
	}
	if base.doneEmoji != "Done" {
		t.Fatalf("doneEmoji = %q, want Done", base.doneEmoji)
	}
}

func TestReactionStageNoneDisables(t *testing.T) {
	p, err := newPlatform("feishu", "https://open.feishu.cn", map[string]any{
		"app_id":         "cli_test",
		"app_secret":     "secret",
		"ack_emoji":      "none",
		"reaction_emoji": "none",
		"done_emoji":     "none",
	})
	if err != nil {
		t.Fatalf("newPlatform: %v", err)
	}
	base := unwrapPlatform(p)
	if base.ackEmoji != "" || base.reactionEmoji != "" || base.doneEmoji != "" {
		t.Fatalf("expected all stage emojis disabled, got ack=%q reaction=%q done=%q",
			base.ackEmoji, base.reactionEmoji, base.doneEmoji)
	}
}

func TestReactionStageCustomOverrides(t *testing.T) {
	p, err := newPlatform("feishu", "https://open.feishu.cn", map[string]any{
		"app_id":         "cli_test",
		"app_secret":     "secret",
		"ack_emoji":      "OK",
		"reaction_emoji": "Typing",
		"done_emoji":     "Thumbsup",
	})
	if err != nil {
		t.Fatalf("newPlatform: %v", err)
	}
	base := unwrapPlatform(p)
	if base.ackEmoji != "OK" || base.reactionEmoji != "Typing" || base.doneEmoji != "Thumbsup" {
		t.Fatalf("custom overrides not applied: ack=%q reaction=%q done=%q",
			base.ackEmoji, base.reactionEmoji, base.doneEmoji)
	}
}

func TestAckStopDoesNotClearUpgradedStage(t *testing.T) {
	p := &Platform{
		ackEmoji:        "Get",
		reactionEmoji:   "OnIt",
		doneEmoji:       "Done",
		activeReactions: map[string]msgReaction{"m1": {id: "rid-onit", emoji: "OnIt"}},
	}
	// Simulate Ack stop after StartTyping has already replaced Get → OnIt.
	stop := func() {
		p.reactionMu.Lock()
		cur, ok := p.activeReactions["m1"]
		p.reactionMu.Unlock()
		if !ok || cur.emoji != p.ackEmoji {
			return
		}
		p.clearReaction("m1")
	}
	stop()
	p.reactionMu.Lock()
	cur, ok := p.activeReactions["m1"]
	p.reactionMu.Unlock()
	if !ok || cur.emoji != "OnIt" || cur.id != "rid-onit" {
		t.Fatalf("ack stop cleared upgraded stage: ok=%v cur=%+v", ok, cur)
	}
}

func TestStartTypingStopDoesNotClearDone(t *testing.T) {
	p := &Platform{
		ackEmoji:        "Get",
		reactionEmoji:   "OnIt",
		doneEmoji:       "Done",
		activeReactions: map[string]msgReaction{"m1": {id: "rid-done", emoji: "Done"}},
	}
	stop := func() {
		p.reactionMu.Lock()
		cur, ok := p.activeReactions["m1"]
		p.reactionMu.Unlock()
		if !ok || cur.emoji != p.reactionEmoji {
			return
		}
		p.clearReaction("m1")
	}
	stop()
	p.reactionMu.Lock()
	cur, ok := p.activeReactions["m1"]
	p.reactionMu.Unlock()
	if !ok || cur.emoji != "Done" {
		t.Fatalf("typing stop cleared Done: ok=%v cur=%+v", ok, cur)
	}
}

func TestPlatformImplementsMessageAcker(t *testing.T) {
	var _ core.MessageAcker = (*Platform)(nil)
	// Compile-time check that AckMessage signature matches.
	var p *Platform
	_ = p.AckMessage
	_ = context.Background
}

func unwrapPlatform(p core.Platform) *Platform {
	switch v := p.(type) {
	case *Platform:
		return v
	case *interactivePlatform:
		return v.Platform
	default:
		panic("unexpected platform type")
	}
}
