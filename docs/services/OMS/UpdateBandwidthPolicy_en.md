# UpdateBandwidthPolicy

This API is used to update the traffic limit rules for a migration task before it is completed.

- Service: OMS (OMS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/tasks/{{task_id}}/bandwidth-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    integer    path    The task ID.
  --bandwidth_policy.[N].end
    required    string    body    The end time of traffic limiting. The format is hh:mm, for example, 12:03.
  --bandwidth_policy.[N].max_bandwidth
    required    integer    body    The maximum bandwidth allowed in a time segment. The unit is byte/s. The value ranges from 1,048,576 bytes/s (equivalent to 1 MB/s) to 209,715,200 bytes/s (equivalent to 200 MB/s).
  --bandwidth_policy.[N].start
    required    string    body    The start time of traffic limiting. The format is hh:mm, for example, 12:03.
```

## Examples

1. Run `hcloud OMS UpdateBandwidthPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OMS UpdateBandwidthPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bandwidth_policy": [
      {
        "end": "value",
        "max_bandwidth": 1,
        "start": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "task_id": 1
  }
}
```

```bash
hcloud OMS UpdateBandwidthPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
