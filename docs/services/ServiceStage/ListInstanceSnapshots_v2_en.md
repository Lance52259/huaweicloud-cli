# ListInstanceSnapshots

This API is used to obtain component instance snapshots.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/instances/{{instance_id}}/snapshots`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_id
    required    string    path    Application ID.
  --component_id
    required    string    path    Component ID.
  --instance_id
    required    string    path    Component instance ID.
  --limit
    optional    integer    query    Number of records to be displayed. If this parameter is specified, pagination query is performed. The value ranges from 0 to 100. If this parameter is not specified, no pagination query is performed. A maximum of 1000 records can be displayed.
  --offset
    optional    integer    query    Offset. Default value: 0.
  --order
    optional    string    query    Descending or ascending order. Default value: desc.
  --snapshot_order_by
    optional    string    query    Sorting field. By default, query results are sorted by creation time. Enumerated values supported: create_time and version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ServiceStage ListInstanceSnapshots/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage ListInstanceSnapshots/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_id": "value",
    "component_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "snapshot_order_by": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ServiceStage ListInstanceSnapshots/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of snapshots.
  snapshots
    array    Snapshot list.
  snapshots.create_time
    integer    Creation time.
  snapshots.description
    string    Description.
  snapshots.instance_id
    string    Component instance ID.
  snapshots.version
    string    Version number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 10,
  "snapshots": [
    {
      "create_time": 1571647078435,
      "description": "xxx",
      "instance_id": "945a7ee0-4bd7-4ae6-bb6a-6fe36e866ce0",
      "version": "1.6"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
