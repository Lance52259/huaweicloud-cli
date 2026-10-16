# ShowEventData

Obtain host configuration from CES.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/V1.0/{project_id}/event-data"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/event-data`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dim.0
    required    string    query    Indicates the indicator dimension. The value format is instance_id,db2f7577-0be3-4369-b5fc-2a84ff47871b.
  --from
    required    integer    query    Indicates the start time for querying data. The value is a UNIX timestamp in ms.
  --namespace
    required    string    query    Indicates the namespace, for example, SYS.ECS.
  --to
    required    integer    query    Indicates the end time for querying data. The value is a UNIX timestamp in ms. The start time must be earlier than the end time.
  --type
    required    string    query    Indicates the event type. The value must start with a letter and can contain a maximum of 64 characters. Only letters, underscores (_) and hyphens (-) are allowed. For example, instance_host_info.
```

## Examples

1. Run `hcloud ManageOneOCHCS ShowEventData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowEventData --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dim.0": "value",
    "from": 1,
    "namespace": "value",
    "to": 1,
    "type": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ShowEventData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datapoints": [
    {
      "timestamp": 1450231200000,
      "type": "instance_host_info",
      "value": "xxx"
    },
    {
      "timestamp": 1450231200000,
      "type": "instance_host_info",
      "value": "xxx"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
