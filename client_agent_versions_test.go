package seclai

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	openapi_types "github.com/oapi-codegen/runtime/types"
)

const testVersionID = "4f8a1c52-0b7e-4d39-9a61-2e5c7d8f9012"

func TestClient_AgentVersionEndpoints(t *testing.T) {
	const (
		page    = `"pagination":{"page":1,"limit":20,"total":1,"pages":1,"has_next":false,"has_prev":false}`
		version = `{"id":"v_2","is_latest":true,"is_live":false,"parent_id":"v_1","saved_at":"2026-12-10T09:00:00Z","saved_by_name":"Ada","saved_by_system":null,"saved_by_user_id":"u_1","tags":["prod"]}`
		live    = `{"api_key_id":null,"from_version_id":null,"promoted_at":"2026-12-09T09:00:00Z","source":"user","to_version_id":"v_1","user_id":"u_1","warnings":[]}`
		move    = `{"api_key_id":null,"from_version_id":"v_1","id":"m_1","moved_at":"2026-12-10T09:00:00Z","source":"user","tag":null,"to_version_id":"v_2","user_id":"u_1","user_name":"Ada","warnings":[{"kind":"x"}]}`
	)
	ctx := context.Background()
	cases := []struct {
		name, response      string
		call                func(c *Client) (any, error)
		method, path, query string
		body                string
		check               func(got any) bool
	}{
		{
			name: "ListAgentVersions", response: `{"data":[` + version + `],"live_promotion":` + live + `,` + page + `}`,
			call: func(c *Client) (any, error) {
				return c.ListAgentVersions(ctx, "a_1", ListOptions{Page: 2, Limit: 5})
			},
			method: "GET", path: "/agents/a_1/versions", query: "limit=5&page=2",
			check: func(got any) bool {
				r := got.(*AgentVersionListResponse)
				return len(r.Data) == 1 && r.Data[0].Id == "v_2" && r.Data[0].IsLatest && r.Data[0].Tags[0] == "prod" &&
					r.LivePromotion != nil && r.LivePromotion.ToVersionId == "v_1" && r.Pagination.Total == 1
			},
		},
		{
			name: "ListAgentVersions without options", response: `{"data":[],` + page + `}`,
			call:   func(c *Client) (any, error) { return c.ListAgentVersions(ctx, "a_1", ListOptions{}) },
			method: "GET", path: "/agents/a_1/versions",
			check: func(got any) bool { return got.(*AgentVersionListResponse).LivePromotion == nil },
		},
		{
			name: "ListAgentVersionHistory", response: `{"data":[` + move + `],` + page + `}`,
			call: func(c *Client) (any, error) {
				return c.ListAgentVersionHistory(ctx, "a_1", ListOptions{Page: 2, Limit: 5})
			},
			method: "GET", path: "/agents/a_1/version-history", query: "limit=5&page=2",
			check: func(got any) bool {
				r := got.(*AgentVersionLedgerResponse)
				return len(r.Data) == 1 && r.Data[0].Tag == nil && *r.Data[0].ToVersionId == "v_2" && len(r.Data[0].Warnings) == 1
			},
		},
		{
			name: "ListAgentVersionHistory without options", response: `{"data":[],` + page + `}`,
			call:   func(c *Client) (any, error) { return c.ListAgentVersionHistory(ctx, "a_1", ListOptions{}) },
			method: "GET", path: "/agents/a_1/version-history",
			check: func(got any) bool { return len(got.(*AgentVersionLedgerResponse).Data) == 0 },
		},
		{
			name: "PromoteAgentVersion", response: `{"latest_version_id":"v_3","live_version_id":"v_2","warnings":[{"kind":"x"}]}`,
			call:   func(c *Client) (any, error) { return c.PromoteAgentVersion(ctx, "a_1", "v_2") },
			method: "POST", path: "/agents/a_1/versions/v_2/promote",
			check: func(got any) bool {
				r := got.(*AgentVersionPromoteResponse)
				return r.LiveVersionId == "v_2" && *r.LatestVersionId == "v_3" && len(r.Warnings) == 1
			},
		},
		{
			name: "SetAgentVersionTag", response: `{"previous_version_id":null,"tag":"prod","version_id":"` + testVersionID + `","warnings":[]}`,
			call:   func(c *Client) (any, error) { return c.SetAgentVersionTag(ctx, "a_1", "prod", testVersionID) },
			method: "PUT", path: "/agents/a_1/version-tags/prod", body: `{"version_id":"` + testVersionID + `"}`,
			check: func(got any) bool {
				r := got.(*AgentVersionTagResponse)
				return r.Tag == "prod" && r.PreviousVersionId == nil && *r.VersionId == testVersionID
			},
		},
		{
			name: "RemoveAgentVersionTag escapes the tag", response: `{"previous_version_id":"v_2","tag":"a/b","version_id":null,"warnings":[]}`,
			call:   func(c *Client) (any, error) { return c.RemoveAgentVersionTag(ctx, "a_1", "a/b") },
			method: "DELETE", path: "/agents/a_1/version-tags/a%2Fb",
			check: func(got any) bool {
				r := got.(*AgentVersionTagResponse)
				return *r.PreviousVersionId == "v_2" && r.VersionId == nil
			},
		},
		{
			name: "SetAgentVersionTag escapes the tag", response: `{}`,
			call:   func(c *Client) (any, error) { return c.SetAgentVersionTag(ctx, "a_1", "a/b", testVersionID) },
			method: "PUT", path: "/agents/a_1/version-tags/a%2Fb", body: `{"version_id":"` + testVersionID + `"}`,
		},
		{
			name: "ListVersionTagNames", response: `{"data":[{"name":"prod"}],` + page + `}`,
			call: func(c *Client) (any, error) {
				return c.ListVersionTagNames(ctx, ListOptions{Page: 2, Limit: 5})
			},
			method: "GET", path: "/agents/version-tags", query: "limit=5&page=2",
			check: func(got any) bool {
				r := got.(*VersionTagNameListResponse)
				return len(r.Data) == 1 && r.Data[0].Name == "prod"
			},
		},
		{
			name: "ListVersionTagNames without options", response: `{"data":[],` + page + `}`,
			call:   func(c *Client) (any, error) { return c.ListVersionTagNames(ctx, ListOptions{}) },
			method: "GET", path: "/agents/version-tags",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var rec requestRecorder
			c := newRecordingServer(t, &rec, 200, "application/json", tc.response)
			got, err := tc.call(c)
			if err != nil {
				t.Fatalf("call: %v", err)
			}
			rec.expect(t, tc.method, tc.path, tc.query)
			if string(rec.rawBody) != tc.body {
				t.Fatalf("body %q, want %q", rec.rawBody, tc.body)
			}
			if tc.check != nil && !tc.check(got) {
				t.Fatalf("decoded %+v", got)
			}
		})
	}
}

func TestClient_VersionTag_RefusesPathChangingTags(t *testing.T) {
	ctx := context.Background()
	for _, tag := range []string{"", " ", ".", ".."} {
		var rec requestRecorder
		c := newRecordingServer(t, &rec, 200, "application/json", `{}`)
		_, setErr := c.SetAgentVersionTag(ctx, "a_1", tag, testVersionID)
		_, removeErr := c.RemoveAgentVersionTag(ctx, "a_1", tag)
		for name, err := range map[string]error{"set": setErr, "remove": removeErr} {
			var cfg *ConfigurationError
			if !errors.As(err, &cfg) {
				t.Errorf("%s %q: want a *ConfigurationError, got %v", name, tag, err)
			}
		}
		if rec.method != "" {
			t.Errorf("tag %q sent %s %s", tag, rec.method, rec.path)
		}
	}
}

func TestClient_PromoteAgentVersion_WithoutThePlan(t *testing.T) {
	var rec requestRecorder
	c := newRecordingServer(t, &rec, 403, "application/json", `{"detail":"no"}`)
	_, err := c.PromoteAgentVersion(context.Background(), "a_1", "v_2")
	var status *APIStatusError
	if !errors.As(err, &status) || status.StatusCode != 403 {
		t.Fatalf("want a 403 *APIStatusError, got %v", err)
	}
}

// Each run, search and save body sends its version fields when set, false
// included, and exactly the body v1.12.0 sent when they are not.
func TestClient_VersionFieldsInBodies(t *testing.T) {
	ctx := context.Background()
	var id openapi_types.UUID
	if err := id.UnmarshalText([]byte(testVersionID)); err != nil {
		t.Fatal(err)
	}
	draft := `"auto_promote":false,"expected_change_id":"` + testVersionID + `"`
	named := `"version_id":"prod"`
	terminal := `{"attempts":[],"error_count":0,"priority":false,"run_id":"r_1","status":"completed"}`
	definition := map[string]any{}
	keys := []MetadataKeyDeclaration{}
	cases := []struct {
		name, response string
		call           func(c *Client) error
		want           string
	}{
		{"RunAgent", terminal, func(c *Client) error {
			_, err := c.RunAgent(ctx, "a_1", AgentRunRequest{VersionId: ptr("prod")})
			return err
		}, `{` + named + `}`},
		{"RunAgent unset", terminal, func(c *Client) error {
			_, err := c.RunAgent(ctx, "a_1", AgentRunRequest{})
			return err
		}, `{}`},
		{"RunAgentAndPoll", terminal, func(c *Client) error {
			_, err := c.RunAgentAndPoll(ctx, "a_1", AgentRunRequest{VersionId: ptr("prod")}, nil)
			return err
		}, `{` + named + `}`},
		{"RunStreamingAgent", terminal, func(c *Client) error {
			events, errs := c.RunStreamingAgent(ctx, "a_1", AgentRunStreamRequest{VersionId: ptr("prod")})
			for range events {
			}
			return <-errs
		}, `{` + named + `}`},
		{"RunStreamingAgentAndWait", terminal, func(c *Client) error {
			_, err := c.RunStreamingAgentAndWait(ctx, "a_1", AgentRunStreamRequest{VersionId: ptr("prod")})
			return err
		}, `{` + named + `}`},
		{"RunStreamingAgentAndWaitWithOptions", terminal, func(c *Client) error {
			_, err := c.RunStreamingAgentAndWaitWithOptions(ctx, "a_1", AgentRunStreamRequest{VersionId: ptr("prod")}, nil)
			return err
		}, `{` + named + `}`},
		{"RunAgentAndPoll unset", terminal, func(c *Client) error {
			_, err := c.RunAgentAndPoll(ctx, "a_1", AgentRunRequest{}, nil)
			return err
		}, `{}`},
		{"RunStreamingAgent unset", terminal, func(c *Client) error {
			events, errs := c.RunStreamingAgent(ctx, "a_1", AgentRunStreamRequest{})
			for range events {
			}
			return <-errs
		}, `{}`},
		{"RunStreamingAgentAndWait unset", terminal, func(c *Client) error {
			_, err := c.RunStreamingAgentAndWait(ctx, "a_1", AgentRunStreamRequest{})
			return err
		}, `{}`},
		{"RunStreamingAgentAndWaitWithOptions unset", terminal, func(c *Client) error {
			_, err := c.RunStreamingAgentAndWaitWithOptions(ctx, "a_1", AgentRunStreamRequest{}, nil)
			return err
		}, `{}`},
		{"SetSlackTriggerConfig unset", `{}`, func(c *Client) error {
			_, err := c.SetSlackTriggerConfig(ctx, "a_1", "t_1", SetSlackTriggerConfigRequest{})
			return err
		}, `{}`},
		{"SearchAgentRuns", `{}`, func(c *Client) error {
			_, err := c.SearchAgentRuns(ctx, AgentTraceSearchRequest{VersionId: &id})
			return err
		}, `{"query":"","version_id":"` + testVersionID + `"}`},
		{"SearchAgentRuns unset", `{}`, func(c *Client) error {
			_, err := c.SearchAgentRuns(ctx, AgentTraceSearchRequest{})
			return err
		}, `{"query":""}`},
		{"UpdateAgent", `{}`, func(c *Client) error {
			_, err := c.UpdateAgent(ctx, "a_1", UpdateAgentRequest{AutoPromote: ptr(false), ExpectedChangeId: &id})
			return err
		}, `{` + draft + `}`},
		{"UpdateAgent unset", `{}`, func(c *Client) error {
			_, err := c.UpdateAgent(ctx, "a_1", UpdateAgentRequest{})
			return err
		}, `{}`},
		{"SetSlackTriggerConfig", `{}`, func(c *Client) error {
			_, err := c.SetSlackTriggerConfig(ctx, "a_1", "t_1", SetSlackTriggerConfigRequest{AutoPromote: ptr(false), ExpectedChangeId: &id})
			return err
		}, `{` + draft + `}`},
		{"SetAcceptedAttachments", `{}`, func(c *Client) error {
			_, err := c.SetAcceptedAttachments(ctx, "a_1", "t_1", SetAcceptedAttachmentsRequest{AutoPromote: ptr(false), ExpectedChangeId: &id})
			return err
		}, `{"accepted_attachments":null,` + draft + `}`},
		{"SetAcceptedAttachments unset", `{}`, func(c *Client) error {
			_, err := c.SetAcceptedAttachments(ctx, "a_1", "t_1", SetAcceptedAttachmentsRequest{})
			return err
		}, `{"accepted_attachments":null}`},
		{"SetMetadataKeys", `{}`, func(c *Client) error {
			_, err := c.SetMetadataKeys(ctx, "a_1", "t_1", SetMetadataKeysRequest{MetadataKeys: keys, AutoPromote: ptr(false), ExpectedChangeId: &id})
			return err
		}, `{"metadata_keys":[],` + draft + `}`},
		{"SetMetadataKeys unset", `{}`, func(c *Client) error {
			_, err := c.SetMetadataKeys(ctx, "a_1", "t_1", SetMetadataKeysRequest{MetadataKeys: keys})
			return err
		}, `{"metadata_keys":[]}`},
		{"UpdateAgentDefinition", `{}`, func(c *Client) error {
			_, err := c.UpdateAgentDefinition(ctx, "a_1", UpdateAgentDefinitionRequest{Definition: definition, ExpectedChangeId: "v_2", AutoPromote: ptr(false)})
			return err
		}, `{"definition":{},"expected_change_id":"v_2","auto_promote":false}`},
		{"UpdateAgentDefinition unset", `{}`, func(c *Client) error {
			_, err := c.UpdateAgentDefinition(ctx, "a_1", UpdateAgentDefinitionRequest{Definition: definition, ExpectedChangeId: "v_2"})
			return err
		}, `{"definition":{},"expected_change_id":"v_2"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var rec requestRecorder
			c := newRecordingServer(t, &rec, 200, "application/json", tc.response)
			if err := tc.call(c); err != nil {
				t.Fatalf("call: %v", err)
			}
			var want map[string]any
			if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(rec.rawBody, &got); err != nil {
				t.Fatalf("body %q: %v", rec.rawBody, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("body %s, want %s", rec.rawBody, tc.want)
			}
		})
	}
}

func TestClient_VersionFieldsDecode(t *testing.T) {
	ctx := context.Background()
	var rec requestRecorder
	c := newRecordingServer(t, &rec, 200, "application/json",
		`{"change_id":"v_1","latest_change_id":"v_2","live_change_id":"v_1","definition":{},"schema_version":"7","run_settings":{"input":"hi","slack_visibility":"channel"}}`)
	def, err := c.GetAgentDefinitionWithOptions(ctx, "a_1", GetAgentDefinitionOptions{VersionID: "live"})
	if err != nil {
		t.Fatal(err)
	}
	if def.ChangeId != "v_1" || *def.LatestChangeId != "v_2" || *def.LiveChangeId != "v_1" || *def.RunSettings.Input != "hi" {
		t.Fatalf("definition decoded as %+v", def)
	}

	c = newRecordingServer(t, &rec, 200, "application/json",
		`{"attempts":[],"error_count":0,"priority":false,"run_id":"r_1","status":"completed","version_id":"v_1","version_named":true,"version_tag":"prod","version_was_live":false}`)
	run, err := c.RunAgent(ctx, "a_1", AgentRunRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if *run.VersionId != "v_1" || !*run.VersionNamed || *run.VersionTag != "prod" || *run.VersionWasLive {
		t.Fatalf("run decoded as %+v", run)
	}

	c = newRecordingServer(t, &rec, 200, "application/json",
		`{"change_id":"`+testVersionID+`","live_change_id":"`+testVersionID+`","version_warnings":["w"]}`)
	agent, err := c.UpdateAgent(ctx, "a_1", UpdateAgentRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if agent.ChangeId.String() != testVersionID || agent.LiveChangeId.String() != testVersionID || len(*agent.VersionWarnings) != 1 {
		t.Fatalf("agent decoded as %+v", agent)
	}
}
