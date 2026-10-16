# RenameInstanceNode

This API is used to change node names in batches.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/nodes/name`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --node_list.[N].name
    required    string    body    Node name. The value can contain 4 to 128 characters. Only digits, letters, hyphens (-), and underscores (_) are allowed.
  --node_list.[N].node_id
    required    string    body    Node ID.
```

## Examples

1. Run `hcloud GaussDB RenameInstanceNode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB RenameInstanceNode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "node_list": [
      {
        "name": "value",
        "node_id": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB RenameInstanceNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Workflow ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "dff1f289-4d23-4942-8d9f-463ea07c010d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
