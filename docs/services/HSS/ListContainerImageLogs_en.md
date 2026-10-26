# ListContainerImageLogs

This API is used to query container image operation logs.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/image/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    optional    integer    query    Maximum time for querying logs
  --event_name
    optional    string    query    Event name
  --event_type
    optional    string    query    Event type.
  --limit
    optional    integer    query    Number of records displayed on each page. The default value is **10**.
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --resource_name
    optional    string    query    Resource name.
  --resource_type
    optional    string    query    Resource type
  --source_ip
    optional    string    query    Source IP address that triggers the event.
  --start_time
    optional    integer    query    Minimum time for querying logs
  --user_name
    optional    string    query    Operator
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListContainerImageLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListContainerImageLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "event_name": "value",
    "event_type": "value",
    "limit": 1,
    "offset": 1,
    "resource_name": "value",
    "resource_type": "value",
    "source_ip": "value",
    "start_time": 1,
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListContainerImageLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of logs
  data_list.[N].resource_name
    string    Resource name.
  data_list.[N].resource_type
    string    Resource type
  data_list.[N].event_name
    string    Event name
  data_list.[N].event_id
    string    Incident ID.
  data_list.[N].event_type
    string    Event type.
  data_list.[N].source_ip
    string    Source IP address that triggers the event.
  data_list.[N].user_name
    string    User who triggers the event.
  data_list.[N].time
    integer    Time when a log is generated
  data_list.[N].content
    string    Log content
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "content": "successfully started container k8s_infer-8995e1d2-c409-4ada-ab1b-77e611497bf1_infer-39cce5d3-8b68-4578-8e5c-77e611497bf1-1824u-role-0-6db9jrd_pool-x-infer-test-04f258c84780d5a52f3bc00dc15aa5e7_ac085160-d5a5-4251-ab06-30e6c33dedc4_0",
      "event_id": "f989**25-b3a4-4d88-b05a-cc***cd1205",
      "event_name": "operation",
      "event_type": "eventtype",
      "resource_name": "name",
      "resource_type": "scc_hss_container/hello-world:*",
      "source_ip": "100.93.10.***",
      "time": 1737465650731,
      "user_name": "usertest"
    }
  ],
  "total_num": 21
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
