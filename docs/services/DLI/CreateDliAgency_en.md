# CreateDliAgency

This API is used to create a DLI agency.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v2/{{project_id}}/agency`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --roles.[N]
    required    array<string>    body    Currently, only obs_adm, dis_adm, ctable_adm, vpc_netadm, smn_adm, and te_admin are supported.
```

## Examples

1. Run `hcloud DLI CreateDliAgency --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateDliAgency --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "roles": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI CreateDliAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "error_cause": "The resource type of the audit log is job, template, or cluster.",
  "error_id": "CS.24002",
  "error_name": "AUDIT_LOG_RESOURCE_TYPE_ERROR",
  "error_suggestion": "Use the correct resource type.",
  "error_time": 1574837373064
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
