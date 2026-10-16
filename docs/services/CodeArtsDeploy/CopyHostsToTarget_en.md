# CopyHostsToTarget

This API is used to clone hosts to the target host cluster in batches.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v1/resources/host-groups/{{group_id}}/hosts/replication`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    Source host cluster ID
  --host_uuids.[N]
    required    array<string>    body    Host ID list
  --target_group_id
    required    string    body    Target host cluster ID
```

## Examples

1. Run `hcloud CodeArtsDeploy CopyHostsToTarget --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy CopyHostsToTarget --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "host_uuids": [
      {}
    ],
    "target_group_id": "value"
  },
  "path": {
    "group_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy CopyHostsToTarget --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  result
    boolean    Returned result
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": true,
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
