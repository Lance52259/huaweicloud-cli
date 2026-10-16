# UpdateQueueProperty

This API is used to update queue property

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/queues/{{queue_name}}/properties`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --queue_name
    required    string    path    name of the queue
  --properties.computeEngine.maxInstance
    optional    integer    body    The maximum number of spark driver that can be launched in the queue.
  --properties.computeEngine.maxPrefetchInstance
    optional    integer    body    The maximum number of pre-launched spark driver.
  --properties.computeEngine.spark.nativeEnabled
    optional    string    body    Whether DLI Native is used. Currently, this involves enabling two operators: Scan and Filter.  Modifying this property for an existing queue requires restarting the queue for the changes to take effect.
  --properties.job.maxConcurrent
    optional    integer    body    The maximum number of tasks that can be run in a spark driver synchronously.
  --properties.job.saveJobResultToJobBucket
    optional    string    body    Whether SQL query results are saved to the user OBS bucket.
  --properties.network.cidrInVpc
    optional    string    body    The vpc value of queue that would be updated.
```

## Examples

1. Run `hcloud DLI UpdateQueueProperty --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UpdateQueueProperty --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "properties": {
      "computeEngine": {
        "maxInstance": 1,
        "maxPrefetchInstance": 1,
        "spark": {
          "nativeEnabled": "value"
        }
      },
      "job": {
        "maxConcurrent": 1,
        "saveJobResultToJobBucket": "value"
      },
      "network": {
        "cidrInVpc": "value"
      }
    }
  },
  "path": {
    "project_id": "value",
    "queue_name": "value"
  }
}
```

```bash
hcloud DLI UpdateQueueProperty --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
