# UpgradeInstance

This API is used to upgrade a CBH instance.

- Service: CBH (CBH)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cbs/instance/upgrade`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    body    Instance ID.
  --upgrade_time
    required    integer    body    Scheduled upgrade time, which must be 24 hours later than the current time.
  --cancel
    optional    boolean    body    Whether to cancel the scheduled upgrade task. Once a task starts, it cannot be canceled.
    - **true**: Cancel
    - **false**: No impact
```

## Examples

```bash
hcloud CBH UpgradeInstance/v2 --cli-profile=profileName --project_id=value --server_id=value --upgrade_time=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "description": "Incorrect request parameters.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "The current version is the latest. There is no need to upgrade. The agent is not started.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
