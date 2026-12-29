// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package auditlog_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/steadybit/cli/v6/internal/auditlog"
	"github.com/steadybit/cli/v6/internal/output"
	"github.com/steadybit/cli/v6/internal/platformtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var ctx = context.Background()

const entries = `[
 {"id":"a","eventName":"experiment.created","eventTime":"2026-09-01T10:00:00Z","principal":{"principalType":"USER","name":"Jane Doe","username":"u-1"},"tenant":{"key":"demo","name":"Demo"},"team":{"id":"t","key":"ADM","name":"Admins"},"trigger":{"triggerType":"HTTP_REQUEST","channel":"UI"}},
 {"id":"b","eventName":"environment.deleted","eventTime":"2026-09-02T11:00:00Z","principal":{"principalType":"ACCESS_TOKEN","name":"CI/CD","tokenType":"ADMIN"},"tenant":{"key":"demo","name":"Demo"},"environment":{"id":"e","name":"Prod","predicate":{}},"trigger":{"triggerType":"HTTP_REQUEST","channel":"CLI"}},
 {"id":"c","eventName":"advice.updated","eventTime":"2026-09-03T12:00:00Z","principal":{"principalType":"BATCH_JOB","username":"system"},"tenant":{"key":"demo","name":"Demo"}},
 {"id":"d","eventName":"experiment.updated","eventTime":"2026-09-04T13:00:00Z","principal":{"principalType":"USER","name":"Jane Doe","username":"u-1"},"tenant":{"key":"demo","name":"Demo"},"trigger":{"triggerType":"HTTP_REQUEST","channel":"STEADYBUDDY","conversationId":"c-1","autoMode":true}}
]`

func TestShowsWhoDidWhat(t *testing.T) {
	p := platformtest.New(t)
	p.Reply("GET /api/audit-log", platformtest.Reply{Body: entries})

	out, err := platformtest.Stdout(t, func() error {
		return auditlog.Show(ctx, p.Client, auditlog.Options{From: "2026-09-01", To: "2026-09-08T12:00:00+02:00"})
	})

	require.NoError(t, err)
	assert.Contains(t, out, "│ 2026-09-01T10:00:00Z │ experiment.created  │ Jane Doe    │ UI                      │ ADM  │             │")
	assert.Contains(t, out, "│ 2026-09-02T11:00:00Z │ environment.deleted │ token CI/CD │ CLI                     │      │ Prod        │")
	assert.Contains(t, out, "│ 2026-09-03T12:00:00Z │ advice.updated      │ batch job   │                         │      │             │")
	assert.Contains(t, out, "│ 2026-09-04T13:00:00Z │ experiment.updated  │ Jane Doe    │ STEADYBUDDY (auto mode) │      │             │")
	q := p.Requests("GET /api/audit-log")[0].Query
	assert.Equal(t, []string{"2026-09-01T00:00:00Z"}, q["from"])
	assert.Equal(t, []string{"2026-09-08T12:00:00+02:00"}, q["to"])
}

func TestPrintsTheEntriesAsJSON(t *testing.T) {
	p := platformtest.New(t)
	p.Reply("GET /api/audit-log", platformtest.Reply{Body: `[{"id":"a","eventName":"x"}]`})

	out, err := platformtest.Stdout(t, func() error { return auditlog.Show(ctx, p.Client, auditlog.Options{Type: "json"}) })

	require.NoError(t, err)
	assert.Equal(t, "[\n  {\n    \"id\": \"a\",\n    \"eventName\": \"x\"\n  }\n]\n", out)
	assert.Empty(t, p.Requests("GET /api/audit-log")[0].Query)
}

// The platform streams one entry per line, although its spec says array.
func TestReadsTheEntriesTheWayThePlatformSendsThem(t *testing.T) {
	p := platformtest.New(t)
	p.Reply("GET /api/audit-log", platformtest.Reply{Body: `{"id":"a","eventName":"experiment.created","eventTime":"2026-09-01T10:00:00Z"}
{"id":"b","eventName":"experiment.deleted","eventTime":"2026-09-02T10:00:00Z"}
`})

	table, err := platformtest.Stdout(t, func() error { return auditlog.Show(ctx, p.Client, auditlog.Options{}) })
	require.NoError(t, err)
	json, err := platformtest.Stdout(t, func() error { return auditlog.Show(ctx, p.Client, auditlog.Options{Type: "json"}) })
	require.NoError(t, err)

	assert.Contains(t, table, "experiment.created")
	assert.Contains(t, table, "experiment.deleted")
	assert.Contains(t, json, "\"id\": \"b\"")
}

func TestJQFiltersTheEntries(t *testing.T) {
	p := platformtest.New(t)
	p.Reply("GET /api/audit-log", platformtest.Reply{Body: entries})
	output.JQ = "length"
	t.Cleanup(func() { output.JQ = "" })

	out, err := platformtest.Stdout(t, func() error { return auditlog.Show(ctx, p.Client, auditlog.Options{}) })

	require.NoError(t, err)
	assert.Equal(t, "4\n", out)
}

func TestSaysWhenThereAreNoEntries(t *testing.T) {
	p := platformtest.New(t)
	p.Reply("GET /api/audit-log", platformtest.Reply{Body: ""})

	table, err := platformtest.Stdout(t, func() error { return auditlog.Show(ctx, p.Client, auditlog.Options{}) })
	require.NoError(t, err)
	json, err := platformtest.Stdout(t, func() error { return auditlog.Show(ctx, p.Client, auditlog.Options{Type: "json"}) })
	require.NoError(t, err)

	assert.Equal(t, "No audit log entries found.\n", table)
	assert.Equal(t, "[]\n", json)
}

func TestRefusals(t *testing.T) {
	p := platformtest.New(t)
	p.Reply("GET /api/audit-log", platformtest.Reply{Status: http.StatusForbidden})

	assert.EqualError(t, auditlog.Show(ctx, p.Client, auditlog.Options{}), "The audit log needs an admin access token.")
	assert.EqualError(t, auditlog.Show(ctx, p.Client, auditlog.Options{From: "last week"}), "--from 'last week' is neither a date like 2026-09-01 nor a time like 2026-09-01T12:00:00Z.")
}
