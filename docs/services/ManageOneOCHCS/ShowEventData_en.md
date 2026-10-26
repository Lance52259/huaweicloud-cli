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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowEventData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowEventData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowEventData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
