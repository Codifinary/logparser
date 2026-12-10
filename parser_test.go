package logparser

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMessagesCarryTheHashOfTheCounterTheyAreCountedIn(t *testing.T) {
	type sent struct {
		level Level
		hash  string
	}
	var got []sent
	p := &Parser{patterns: map[patternKey]*patternStat{}, onMsgCb: func(_ time.Time, level Level, hash string, _ string) {
		got = append(got, sent{level, hash})
	}}
	for _, m := range []Message{
		{Level: LevelError, Content: "failed to reach upstream alpha"},
		{Level: LevelError, Content: "failed to reach upstream bravo"},
		{Level: LevelWarning, Content: "failed to reach upstream bravo"},
		{Level: LevelInfo, Content: "request served"},
	} {
		p.inc(m)
	}

	counters := map[sent]int{}
	for _, c := range p.GetCounters() {
		counters[sent{c.Level, c.Hash}] = c.Messages
	}
	alpha, bravo := NewPattern("failed to reach upstream alpha").Hash(), NewPattern("failed to reach upstream bravo").Hash()
	assert.Equal(t, []sent{{LevelError, alpha}, {LevelError, alpha}, {LevelWarning, bravo}, {LevelInfo, ""}}, got,
		"a message folded into a near pattern carries that pattern's hash")
	assert.Equal(t, map[sent]int{{LevelError, alpha}: 2, {LevelWarning, bravo}: 1, {LevelInfo, ""}: 1}, counters)
}
