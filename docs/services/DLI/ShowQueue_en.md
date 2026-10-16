# ShowQueue

This API is used to list details of a specific queue in a project.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/queues/{{queue_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --queue_name
    required    string    path    Name of a queue to be queried.
```

## Examples

```bash
hcloud DLI ShowQueue --cli-profile=profileName --project_id=value --queue_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "charging_mode": 1,
  "create_time": 1559529407904,
  "cu_count": 16,
  "cu_scale_in_limit": "",
  "cu_scale_out_limit": "",
  "cu_spec": 16,
  "description": "test0",
  "enterprise_project_id": "0",
  "is_success": true,
  "message": "",
  "owner": "ei_dlics_c00228924",
  "queue_name": "carbon",
  "queue_type": "sql",
  "resource_id": "3fa02d0e-8a6a-4ad8-bc22-b1053a5124e6",
  "resource_mode": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
