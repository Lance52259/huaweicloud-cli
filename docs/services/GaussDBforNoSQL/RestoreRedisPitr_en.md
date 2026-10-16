# RestoreRedisPitr

Restore the current GeminiDB Redis instance to a specified point in time.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/redis/instances/{{instance_id}}/pitr`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --restore_time
    required    string    body    **Definition**
    Time point to which data is restored in the yyyy-mm-ddThh:mm:ssZ format. T is the separator between calendar and hourly notation of time, and Z indicates the time zone offset.
    For details, see parameter values under restore_time in Table 4.
    **Range**
    N/A
```

## Examples

```bash
hcloud GaussDBforNoSQL RestoreRedisPitr --cli-profile=profileName --project_id=value --instance_id=value --restore_time=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "20f793fd-2703-4339-bfb5-f1c9065b15c8"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
