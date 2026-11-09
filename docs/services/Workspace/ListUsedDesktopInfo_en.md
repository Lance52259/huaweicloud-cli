# ListUsedDesktopInfo

Queries desktop usage duration. This API has been discarded and is not recommended. You are advised to use the APIs for [querying desktop usage statistics](https://console.huaweicloud.com/apiexplorer/#/openapi/Workspace/doc?api=ListDesktopUsageMetric) and [querying user usage statistics](https://console.huaweicloud.com/apiexplorer/#/openapi/Workspace/doc?api=ListUserUsageMetric).

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/statistics/used`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_ids.[N]
    optional    array<string>    body    Desktop ID set.
  --desktop_user_domain
    optional    string    body    Domain to which the desktop user belongs. The default domain is the primary domain.
  --desktop_username
    optional    string    body    If the username of the desktop is specified, only the usage time of the user is queried.
  --end_time
    optional    string    body    End time. The format is yyyy-MM-dd (UTC time). If this parameter is not specified, data of the latest 15 days is queried by default. Data of a maximum of 31 days can be queried.
  --group_by_type
    optional    string    body    Statistics collection mode. If this parameter is not transferred, the default value is day. Options:
    - DAY: by day.
    - HOUR: by hour.
  --limit
    optional    integer    body    Number of information items to be returned in the query result. This parameter is used for pagination query. The value ranges from 0 to 100. The default value is **100**.
  --offset
    optional    integer    body    Sequence number of the first data record to be returned. This parameter is used for pagination query. The value ranges from 0 (default) to 2147483647.
  --start_time
    optional    string    body    Start time. The format is yyyy-MM-dd (UTC time). If this parameter is not specified, data of the latest 15 days is queried by default. Data of a maximum of 31 days can be queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListUsedDesktopInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListUsedDesktopInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "desktop_user_domain": "string",
    "desktop_username": "string",
    "end_time": "string",
    "group_by_type": "DAY",
    "limit": 0,
    "offset": 0,
    "start_time": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListUsedDesktopInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  desktop_used_info_list.[N].desktop_id
    string    Desktop ID.
  desktop_used_info_list.[N].desktop_username
    string    User.
  desktop_used_info_list.[N].used_info_list.[N].date
    string    Date. The format is yyyy-MM-dd (UTC time).
  desktop_used_info_list.[N].used_info_list.[N].use_time
    string    Total online duration, in hours. The value is accurate to two decimal places, for example, 1.32.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desktop_used_info_list": [
    {
      "desktop_id": "c6e6dbd7-c950-471d-a6a7-01d0fb62f450",
      "used_info_list": [
        {
          "date": "2022-12-09",
          "use_time": 12.62
        },
        {
          "date": "2022-12-10",
          "use_time": 2.62
        },
        {
          "date": "2022-12-11",
          "use_time": 1.02
        },
        {
          "date": "2022-12-12",
          "use_time": 0
        },
        {
          "date": "2022-12-13",
          "use_time": 0
        },
        {
          "date": "2022-12-14",
          "use_time": 3.87
        },
        {
          "date": "2022-12-15",
          "use_time": 3.56
        }
      ]
    },
    {
      "desktop_id": "d5367f84-1d64-498e-9b92-093002ac6ce9",
      "used_info_list": [
        {
          "date": "2022-12-09",
          "use_time": 10.56
        },
        {
          "date": "2022-12-10",
          "use_time": 1.38
        },
        {
          "date": "2022-12-11",
          "use_time": 0
        },
        {
          "date": "2022-12-12",
          "use_time": 0
        },
        {
          "date": "2022-12-13",
          "use_time": 0
        },
        {
          "date": "2022-12-14",
          "use_time": 3.87
        },
        {
          "date": "2022-12-15",
          "use_time": 3.56
        }
      ]
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
