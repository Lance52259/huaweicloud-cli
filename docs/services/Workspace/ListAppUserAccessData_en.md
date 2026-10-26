# ListAppUserAccessData

Query statistics about Application Streaming access. You can query data of a maximum of 30 days at a time, and data of the past 30 days.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/statistics/metrics/app-user-access`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    string    query    Query end time (UTC), for example, 2022-05-11T11:45:42Z. "
  --start_time
    required    string    query    Query start time (UTC), for example, 2022-05-11T11:45:42Z. "
  --limit
    optional    integer    query    The value of **limit** ranges from 1 to 100 and defaults to **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --sort_field
    optional    string    query    Sorting by metric.
    **access_failed_count**: by the number of access failures
    **last_access_failed_time**: by the latest access failure time
  --sort_type
    optional    string    query    Direction of sorting by metric. This parameter must be used together with **sort_field**.
    **DESC**: Returns data in descending order.
    **ASC**: Returns data in ascending order.
  --username
    optional    string    query    Username (fuzzy match).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListAppUserAccessData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListAppUserAccessData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "start_time": "value",
    "username": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListAppUserAccessData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  items.[N].username
    string    Username.
  items.[N].access_failed_count
    integer    Number of access failures.
  items.[N].last_access_failed_time
    string    Time when the last access fails. The value is in UTC format, for example, 2022-05-11T11:45:42Z.
  items.[N].error_code
    string    Error code.
  items.[N].error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "access_failed_count": 3,
      "error_code": "WKS.xxx",
      "error_msg": "login failed.",
      "last_access_failed_time": "2022-05-11T11:45:42Z",
      "username": "xxxx"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
