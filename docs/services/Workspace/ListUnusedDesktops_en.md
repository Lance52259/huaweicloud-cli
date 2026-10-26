# ListUnusedDesktops

Queries desktops that are idle in a specified period. This API has been discarded and is not recommended. You are advised to use the APIs for [querying desktop usage statistics](https://console.huaweicloud.com/apiexplorer/#/openapi/Workspace/doc?api=ListDesktopUsageMetric) and [querying user usage statistics](https://console.huaweicloud.com/apiexplorer/#/openapi/Workspace/doc?api=ListUserUsageMetric).

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/statistics/unused`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    optional    string    query    End time: The value consists of a date and time in UTC format. The format is yyyy-MM-ddTHH:mm:ss.SSSZ. If this parameter is not specified, unused desktops from the current day to the previous day are queried.
  --limit
    optional    integer    query    Number of information items to be returned in the query result. This parameter is used for pagination query. The value ranges from 0 to 2000. The default value is **1000**.
  --offset
    optional    integer    query    Start position of the data record to be returned. This parameter is used for pagination query. The value ranges from 0 to 2000. The default value is **0**.
  --start_time
    optional    string    query    Start time: The value consists of a date and time in UTC format. The format is yyyy-MM-ddTHH:mm:ss.SSSZ. If this parameter is not specified, unused desktops from the current day to the previous day are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListUnusedDesktops --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListUnusedDesktops --skeleton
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
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListUnusedDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  unused_desktops.[N].desktop_id
    string    Desktop ID.
  unused_desktops.[N].compute_name
    string    Desktop name.
  unused_desktops.[N].create_time
    string    Time when a desktop is created.
  unused_desktops.[N].disconnect_time
    string    Last disconnection time.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 2,
  "unused_desktops": [
    {
      "compute_name": "ZYZ08",
      "create_time": "2022-08-08T02:34:05.202Z",
      "desktop_id": "e0367f84-1d64-498e-9b92-093002ac3ce8",
      "disconnect_time": "2022-08-08T02:39:00.000Z"
    },
    {
      "compute_name": "wangyan8301",
      "create_time": "2022-08-08T02:34:05.202Z",
      "desktop_id": "b8eb2ac0-4540-4409-857f-df5e2de07546",
      "disconnect_time": "2022-08-08T02:39:00.000Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
