# ListQueueProperties

list queue properties

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v3/{{project_id}}/queues/{{queue_name}}/properties`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --queue_name
    required    string    path    Name of the queue
  --limit
    optional    integer    query    Number of records on the current page.
  --offset
    optional    integer    query    offset
```

## Examples

```bash
hcloud DLI ListQueueProperties --cli-profile=profileName --project_id=value --queue_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    -
  message
    string    -
  properties
    array    -
  properties.key
    string    Keys of the queue property: computeEngine.maxInstances: Maximum number of Spark drivers that can be started by the queue. computeEngine.maxPrefetchInstance: Maximum number of Spark drivers that can be pre-fetched by the queue. job.maxConcurrent: Maximum number of tasks that a single Spark driver can run. multipleSc.support: Whether multiple Spark drivers are supported. job.saveJobResultToJobBucket: Whether SQL query results are saved to the user OBS bucket. 'true' indicates that save to user OBS bucket. computeEngine.spark.nativeEnabled: Whether DLI Native is used.
  properties.value
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "ok",
  "properties": [
    {
      "key": "computeEngine.maxInstance",
      "value": "2"
    },
    {
      "key": "computeEngine.maxPrefetchInstance",
      "value": "1"
    },
    {
      "key": "job.maxConcurrent",
      "value": "32"
    },
    {
      "key": "multipleSc.support",
      "value": "true"
    }
  ]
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
