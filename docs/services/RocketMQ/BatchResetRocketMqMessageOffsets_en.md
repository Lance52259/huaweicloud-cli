# BatchResetRocketMqMessageOffsets

This API is used to reset consumer offset in batches.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `POST /v2/{{project_id}}/rocketmq/instances/{{instance_id}}/groups/reset-message-offset`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --groups.[N]
    optional    array<string>    body    **Definition**
    Consumer group list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --timestamp
    optional    integer    body    **Definition**
    Reset time. **-1** indicates the latest point.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ BatchResetRocketMqMessageOffsets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ BatchResetRocketMqMessageOffsets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "groups": [
      {}
    ],
    "timestamp": 0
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
hcloud RocketMQ BatchResetRocketMqMessageOffsets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**
    Task ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "8abfa7b27fd97930017fd99a8aab0165"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
