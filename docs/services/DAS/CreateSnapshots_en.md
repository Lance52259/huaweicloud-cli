# CreateSnapshots

Create a snapshot

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/instance/create-snapshot`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --connection_id
    required    string    path    Connection ID
  --modules.[N]
    required    array<integer>    body    Types of snapshots to create (0-metadata lock, 1-innodb waiting lock, 2-recent deadlock)
```

## Examples

1. Run `hcloud DAS CreateSnapshots --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateSnapshots --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "modules": [
      {}
    ]
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateSnapshots --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether the operation succeeded
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
