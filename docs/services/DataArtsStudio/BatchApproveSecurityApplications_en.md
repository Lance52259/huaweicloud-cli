# BatchApproveSecurityApplications

This API is used to approve service tickets.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/security/openapi/permission-approve/batch-approve`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --ids.[N]
    optional    array<string>    body    id
  --reason
    optional    string    body    Reason for approval or rejection
```

## Examples

1. Run `hcloud DataArtsStudio BatchApproveSecurityApplications --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchApproveSecurityApplications --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ids": [
      {}
    ],
    "reason": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio BatchApproveSecurityApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    string    Service ticket ID
  [N].status
    string    Review result. The value can be **SUCCESS** or **FAIL**.
  [N].message
    string    Error message
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "id": "a123123412414324",
    "message": "failed reason",
    "status": "SUCCESS"
  }
]
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
