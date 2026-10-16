# CreateAutoExpireScanTask

This API is used to create an expired key scan task. Redis 3.0 does not support expired key scan.
 The keyspace will be scanned to release the memory used by expired keys that were not released due to the lazy free mechanism.
 This scan is on the master node of the instance and will affect instance performance.


- Service: DCS (DCS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/scan-expire-keys-task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud DCS CreateAutoExpireScanTask --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Expired key scan ID.
  instance_id
    string    Instance ID.
  status
    string    Scan task status.
  scan_type
    string    Scan mode.
  created_at
    string    Time when a scan task is created. The format is "2020-06-15T02:21:18.669Z".
  started_at
    string    Time when a scan task started. The format is "2020-06-15T02:21:18.669Z". (The value is null and is not returned when the scan task is being created.)
  finished_at
    string    Time when a scan task ended. The format is "2020-06-15T02:21:18.669Z". (The value is null and is not returned when the scan task is being created.)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2020-06-15T02:21:18.669Z",
  "id": "aa735b6f-3d70-44e3-9771-66c6fae7459a",
  "instance_id": "5560df16-cebf-4473-95c4-d1b573c16e79",
  "scan_type": "manual",
  "status": "waiting"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4818",
  "error_msg": "Do not support auto expire scan."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
