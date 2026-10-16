# CreateCnf

This API is used to create a configuration file.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/lgsconf/submit`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster where the configuration file is to be created.
  --conf_content
    required    string    body    Configuration file content.
  --name
    required    string    body    Configuration file name. It can contain 4 to 32 characters. Only digits, letters, hyphens (-), and underscores (_) are allowed. The value must start with a letter.
  --setting.queue_type
    required    string    body    An internal queue model for event buffering. **memory** indicates a memory-based traditional queue, and **persisted** indicates a disk-based ACKed persistent queue. The default value is **memory**.
  --desc
    optional    string    body    Configuration File Description。
  --sensitive_words.[N]
    optional    array<string>    body    "Sensitive character replacement."
    "Enter a list of sensitive strings to be hidden. After configuring the hidden string list, all strings in the list will be hidden as *** in the returned configuration content (the list supports a maximum of 20 items, and the maximum length of a single string is 512 bytes)."
  --setting.batch_delay_ms
    optional    integer    body    Minimum waiting time of an event to be scheduled by the pipeline. The unit is millisecond.
  --setting.batch_size
    optional    integer    body    Maximum number of events that a worker thread collects from inputs before attempting to execute its filters and outputs. A larger value is more effective but increases memory overhead. The default value is 125.
  --setting.queue_check_point_writes
    optional    integer    body    Maximum number of written events before forcing a checkpoint when persistent queues are enabled. The default value is **1024**.
  --setting.queue_max_bytes_mb
    optional    integer    body    Total capacity of the persistent queue in unit of MB. Make sure the capacity of your disk drive is greater than the value you specify here. The default value is **1024 MB**.
  --setting.workers
    optional    integer    body    Number of working threads in the Filters and Outputs phases of parallel pipelines. The default value is the number of CPU cores.
```

## Examples

1. Run `hcloud CSS CreateCnf/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS CreateCnf/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "conf_content": "value",
    "desc": "value",
    "name": "value",
    "sensitive_words": [
      {}
    ],
    "setting": {
      "batch_delay_ms": 1,
      "batch_size": 1,
      "queue_check_point_writes": 1,
      "queue_max_bytes_mb": 1,
      "queue_type": "value",
      "workers": 1
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS CreateCnf/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
