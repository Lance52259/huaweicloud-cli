# SetRedisPitrPolicy

Set the policy for restoring a GeminiDB Redis instance to a specified point in time.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/redis/instances/{{instance_id}}/pitr/policy`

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
  --enabled
    required    boolean    body    **Definition**
    Whether PITR is enabled for a GeminiDB Redis instance
    **Range**
    - true: indicates that the point-in-time restoration is enabled for the instance.
    - false: indicates that the point-in-time restoration is disabled for the instance.
  --interval
    optional    integer    body    **Definition**
    Interval for backing up data. The default value is 20, in minutes, and the value ranges from 5 to 120.
    For example, if interval is set to 20 minutes, data will be recovered every 20 minutes. Shorter intervals may affect performance and demand additional storage.
    **Range**
    5 to 120
  --keep_days
    optional    integer    body    **Definition**
    Backup retention days. The default value is 1, in days, and the value ranges from 1 to 7.
    **Range**
    1 to 7
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL SetRedisPitrPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL SetRedisPitrPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enabled": true,
    "interval": 1,
    "keep_days": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL SetRedisPitrPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
