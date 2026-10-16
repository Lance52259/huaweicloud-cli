# ListLogContext

Querying Context LogsThis interface is used to query several logs before and after a specified log.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/groups/{{log_group_id}}/streams/{{log_stream_id}}/context`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_group_id
    required    string    path    Log group ID. For details about how to obtain the log group ID, see [Obtaining Project ID, Account ID, Log Group ID, and Log Stream ID] (lts_api_0006.xml).
  --log_stream_id
    required    string    path    Log stream ID. For details about how to obtain the log stream ID, see [Obtaining Project ID, Account ID, Log Group ID, and Log Stream ID] (lts_api_0006.xml).
  --__time__
    optional    string    body    Single-line sequence number of a log. The field value must be obtained from the log result. The value is a nanosecond-level timestamp.
  --backwards_size
    optional    integer    body    Specifies the number of logs before the start log. The value ranges from 0 to 500. The default value is 100.
  --forwards_size
    optional    integer    body    Specifies the number of logs after the start log. The value ranges from 0 to 500. The default value is 100.
  --line_num
    optional    string    body    Single-line sequence number of a log. The field value must be obtained from the log result. The value is a nanosecond-level timestamp.
  --scroll_id
    optional    string    body    -
```

## Examples

1. Run `hcloud LTS ListLogContext --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListLogContext --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "__time__": "value",
    "backwards_size": 1,
    "forwards_size": 1,
    "line_num": "value",
    "scroll_id": "value"
  },
  "path": {
    "log_group_id": "value",
    "log_stream_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud LTS ListLogContext --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backwards_count": 1,
  "forwards_count": 2,
  "logs": [
    {
      "content": "2024-09-01/09:30:00 this log is Error NO 1",
      "labels": {
        "appName": "default_appname",
        "category": "LTS",
        "clusterId": "CONFIG_FILE",
        "clusterName": "CONFIG_FILE",
        "containerName": "CONFIG_FILE",
        "nameSpace": "CONFIG_FILE",
        "podName": "default_procname"
      },
      "line_num": "1725154215000000000"
    },
    {
      "content": "2024-09-01/09:30:01 this log is Error NO 1",
      "labels": {
        "appName": "default_appname",
        "category": "LTS",
        "clusterId": "CONFIG_FILE",
        "clusterName": "CONFIG_FILE",
        "containerName": "CONFIG_FILE",
        "nameSpace": "CONFIG_FILE",
        "podName": "default_procname"
      },
      "line_num": "1725154216000000000"
    },
    {
      "content": "2024-09-01/09:30:02 this log is Error NO 1",
      "labels": {
        "appName": "default_appname",
        "category": "LTS",
        "clusterId": "CONFIG_FILE",
        "clusterName": "CONFIG_FILE",
        "containerName": "CONFIG_FILE",
        "nameSpace": "CONFIG_FILE",
        "podName": "default_procname"
      },
      "line_num": "1725154217000000000"
    }
  ],
  "total_count": 3
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.0009",
  "error_msg": "Failed to validate the request body"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "Invalid projectId"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
