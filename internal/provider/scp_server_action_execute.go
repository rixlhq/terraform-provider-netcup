package provider

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/rixlhq/terraform-provider-netcup/internal/scpclient"
)

// serverActionRequest is one invocation of an entry in actionSpecs, shared by
// the netcup_scp_server_action resource and action.
type serverActionRequest struct {
	serverID int64
	action   string
	args     map[string]string
	body     string
}

// serverActionNames returns the supported values of the action attribute.
func serverActionNames() []string {
	return slices.Sorted(maps.Keys(actionSpecs))
}

func serverActionDescription() string {
	return "Action to execute. Supported: `" + strings.Join(serverActionNames(), "`, `") + "`."
}

// runServerAction builds and sends the request, waiting for any task it starts.
// A nil client yields scpclient.ErrNotConfigured.
func runServerAction(ctx context.Context, client *scpclient.Client, in serverActionRequest) error {
	spec, ok := actionSpecs[in.action]
	if !ok {
		return fmt.Errorf("unsupported action %q", in.action)
	}

	body, err := spec.bodyBuilder(in.args, in.body)
	if err != nil {
		return err
	}

	path, err := actionPath(spec, in.serverID, in.action, in.args)
	if err != nil {
		return err
	}

	return sendActionRequest(ctx, client, spec.method, path, body)
}

func sendActionRequest(ctx context.Context, client *scpclient.Client, method, path string, body []byte) error {
	var err error
	switch method {
	case http.MethodPost:
		_, err = client.Post(ctx, path, body)
	case http.MethodPatch:
		_, err = client.Patch(ctx, path, body)
	case http.MethodPut:
		_, err = client.Put(ctx, path, body)
	case methodDelete:
		_, err = client.Delete(ctx, path)
	default:
		return fmt.Errorf("unsupported HTTP method %q", method)
	}
	return err
}
