# ShowRedisPitrPolicy

Query the policy for restoring a GeminiDB Redis instance to a specified point in time.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/redis/instances/{{instance_id}}/pitr/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
```

## Examples

```bash
hcloud GaussDBforNoSQL ShowRedisPitrPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  enabled
    boolean    **Definition**
    Whether PITR is enabled for a GeminiDB Redis instance
    **Range**
    - true: PITR is enabled for the instance.
    - false: PITR is disabled for the instance.
  interval
    integer    **Definition**
    Interval for backing up data. This parameter is returned only when restoring Redis data to a specified time point is enabled.
    **Range**
    N/A
  keep_days
    integer    **Definition**
    Days to retain the generated backups. This parameter is returned only when restoring Redis data to a specified time point is enabled.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enabled": true,
  "interval": 20,
  "keep_days": 7
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
