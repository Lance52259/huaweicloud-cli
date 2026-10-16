# UpdateReadAndWriteStrategy

This API is used to modify the read policy of the DB instance associated with a DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/action/read-write-strategy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --read_weight
    required    object    body    Read weights of the primary DB instance and its read replicas.
```

## Examples

1. Run `hcloud DDM UpdateReadAndWriteStrategy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM UpdateReadAndWriteStrategy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "read_weight": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM UpdateReadAndWriteStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "175f5aff-xxxx-xxxx-xxxx-d0858982bbec",
  "success": true
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
