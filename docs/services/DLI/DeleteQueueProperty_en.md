# DeleteQueueProperty

This API is used to delete queue property

- Service: DLI (DLI)
- API Version: v1
- Request: `DELETE /v3/{{project_id}}/queues/{{queue_name}}/properties`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --queue_name
    required    string    path    name of the queue
  --keys.[N]
    required    array<string>    body    keys that would be deleted
    ranges are as follows：
    computeEngine.maxInstance
    computeEngine.maxPrefetchInstance
    job.maxConcurrent
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI DeleteQueueProperty --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI DeleteQueueProperty --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "keys": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "queue_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI DeleteQueueProperty --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "string"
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
