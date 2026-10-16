# DeleteInstancesSession

Close the instance node session.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/redis/nodes/{{node_id}}/sessions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --node_id
    required    string    path    Node ID.
  --is_all
    required    boolean    body    Indicates whether to delete all sessions.
  --session_ids.[N]
    optional    array<string>    body    ID of the session to be deleted.  When is_all is set to false, session_ids is mandatory.
```

## Examples

1. Run `hcloud GaussDBforNoSQL DeleteInstancesSession --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL DeleteInstancesSession --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "is_all": true,
    "session_ids": [
      {}
    ]
  },
  "path": {
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL DeleteInstancesSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
