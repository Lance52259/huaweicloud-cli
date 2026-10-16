# ShowGetConfDetail

This API is used to query the configuration file content.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/lgsconf/confdetail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to query.
  --name
    required    string    query    Configuration file name.
```

## Examples

```bash
hcloud CSS ShowGetConfDetail/v1 --cli-profile=profileName --project_id=value --cluster_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Configuration file name.
  status
    string    Configuration file status.
  confContent
    string    Configuration file content.
  setting.workers
    integer    Number of working threads in the Filters and Outputs phases of parallel pipelines. The default value is the number of CPU cores.
  setting.batch_size
    integer    Maximum number of events that a worker thread collects from inputs before attempting to execute its filters and outputs. A larger value is more effective but increases memory overhead. The default value is 125.
  setting.batch_delay_ms
    integer    Minimum waiting time of an event to be scheduled by the pipeline. The unit is millisecond.
  setting.queue_type
    string    An internal queue model for event buffering. **memory** indicates a memory-based traditional queue, and **persisted** indicates a disk-based ACKed persistent queue. The default value is **memory**.
  setting.queue_check_point_writes
    integer    Maximum number of written events before forcing a checkpoint when persistent queues are enabled. The default value is **1024**.
  setting.queue_max_bytes_mb
    integer    Total capacity of the persistent queue in unit of MB. Make sure the capacity of your disk drive is greater than the value you specify here. The default value is **1024 MB**.
  updateAt
    string    Update time.
  desc
    string    Configuration File Description.
  sensitiveWordsShielding
    boolean    Whether to hide sensitive words.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "confContent": "xxxxxxxx",
  "name": "conf1",
  "setting": {
    "batchDelayMs": 50,
    "batchSize": 125,
    "queueCheckPointWrites": 1024,
    "queueMaxBytesMb": 1024,
    "queueType": "persisted",
    "workers": 2
  },
  "status": "available",
  "updateAt": "2021-09-29T02:44:44"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
