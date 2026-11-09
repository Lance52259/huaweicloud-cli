# UpdateBandwidthPolicy

This API is used to update the traffic limit rules for a migration task before it is completed.

- Service: OMS (OMS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/tasks/{{task_id}}/bandwidth-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OMS UpdateBandwidthPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OMS UpdateBandwidthPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth_policy": [
      {
        "end": "23:59",
        "max_bandwidth": 5242880,
        "start": "00:00"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "task_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud OMS UpdateBandwidthPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
