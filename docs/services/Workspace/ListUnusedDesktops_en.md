# ListUnusedDesktops

Queries desktops that are idle in a specified period. This API has been discarded and is not recommended. You are advised to use the APIs for [querying desktop usage statistics](https://console.huaweicloud.com/apiexplorer/#/openapi/Workspace/doc?api=ListDesktopUsageMetric) and [querying user usage statistics](https://console.huaweicloud.com/apiexplorer/#/openapi/Workspace/doc?api=ListUserUsageMetric).

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/statistics/unused`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Workspace ListUnusedDesktops --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListUnusedDesktops --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud Workspace ListUnusedDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
