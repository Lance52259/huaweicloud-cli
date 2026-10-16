# ShowResourceHistoryNew

Query resource sort of the running status of an application.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{application_id}}/resource-history-new`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --application_id
    required    string    path    Indicates the application ID.
  --resource_type
    required    string    query    Indicates the type of resource.
  --time
    required    string    query    Indicates the time. Valid values are last30m,last1h,last1d,last7d,last1M.
  --filter
    optional    string    query    Indicates the filter condition. The suggested values are {name:"cpuUsage",start:0,end:20},{name:"cpuUsage",start:20,end:80},{name:"cpuUsage",start:80,end:100},{name:"memoryUsage",start:0,end:20},{name:"memoryUsage",start:20,end:80},{name:"memoryUsage",start:80,end:100},{name:"diskUsage",start:0,end:20},{name:"diskUsage",start:20,end:80},{name:"diskUsage",start:80,end:100}.
  --limit
    optional    string    query    Indicates the number of records displayed on each page. The value ranges from 1 to 1000. The default value is 10.
  --search_name
    optional    string    query    Indicates the research condition. Valid values are id and name.
  --search_value
    optional    string    query    Indicates the research value.
  --sort_by
    optional    string    query    Indicates the sort factor. The valid values are cpuUsage, memoryUsage and diskUsage.
  --sort_order
    optional    boolean    query    Indicates the sort by. The valid values are true and false.
  --start
    optional    string    query    Indicates the start position for pagination query. The default value is 0..
```

## Examples

1. Run `hcloud ManageOneSCHCS ShowResourceHistoryNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowResourceHistoryNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "filter": "value",
    "limit": "value",
    "resource_type": "value",
    "search_name": "value",
    "search_value": "value",
    "sort_by": "value",
    "sort_order": true,
    "start": "value",
    "time": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowResourceHistoryNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resultCount": 1,
  "resultData": [
    {
      "cpu_average_usage": 3.6650000000000005,
      "cpu_max_usage": 3.73,
      "cpu_usage_detail": [
        {
          "timestamp": "1592356500000",
          "timestampStr": "2020-06-17 09:15:00",
          "value": null
        },
        {
          "timestamp": "1592356800000",
          "timestampStr": "2020-06-17 09:20:00",
          "value": "3.61"
        },
        {
          "timestamp": "1592357100000",
          "timestampStr": "2020-06-17 09:25:00",
          "value": "3.69"
        },
        {
          "timestamp": "1592357400000",
          "timestampStr": "2020-06-17 09:30:00",
          "value": "3.69"
        },
        {
          "timestamp": "1592357700000",
          "timestampStr": "2020-06-17 09:35:00",
          "value": "3.59"
        },
        {
          "timestamp": "1592358000000",
          "timestampStr": "2020-06-17 09:40:00",
          "value": "3.68"
        },
        {
          "timestamp": "1592358300000",
          "timestampStr": "2020-06-17 09:45:00",
          "value": "3.73"
        }
      ],
      "disk_average_usage": 40.72,
      "disk_max_usage": 40.72,
      "disk_usage_detail": [
        {
          "timestamp": "1592356500000",
          "timestampStr": "2020-06-17 09:15:00",
          "value": null
        },
        {
          "timestamp": "1592356800000",
          "timestampStr": "2020-06-17 09:20:00",
          "value": "40.72"
        },
        {
          "timestamp": "1592357100000",
          "timestampStr": "2020-06-17 09:25:00",
          "value": "40.72"
        },
        {
          "timestamp": "1592357400000",
          "timestampStr": "2020-06-17 09:30:00",
          "value": "40.72"
        },
        {
          "timestamp": "1592357700000",
          "timestampStr": "2020-06-17 09:35:00",
          "value": "40.72"
        },
        {
          "timestamp": "1592358000000",
          "timestampStr": "2020-06-17 09:40:00",
          "value": "40.72"
        },
        {
          "timestamp": "1592358300000",
          "timestampStr": "2020-06-17 09:45:00",
          "value": "40.72"
        }
      ],
      "id": "61110fdf-db92-4c04-9381-49ccedbd50d1",
      "layer": "virtual",
      "memory_average_usage": 20.763333333333332,
      "memory_max_usage": 21.1,
      "memory_usage_detail": [
        {
          "timestamp": "1592356500000",
          "timestampStr": "2020-06-17 09:15:00",
          "value": null
        },
        {
          "timestamp": "1592356800000",
          "timestampStr": "2020-06-17 09:20:00",
          "value": "20.45"
        },
        {
          "timestamp": "1592357100000",
          "timestampStr": "2020-06-17 09:25:00",
          "value": "21.10"
        },
        {
          "timestamp": "1592357400000",
          "timestampStr": "2020-06-17 09:30:00",
          "value": "20.41"
        },
        {
          "timestamp": "1592357700000",
          "timestampStr": "2020-06-17 09:35:00",
          "value": "21.09"
        },
        {
          "timestamp": "1592358000000",
          "timestampStr": "2020-06-17 09:40:00",
          "value": "20.45"
        },
        {
          "timestamp": "1592358300000",
          "timestampStr": "2020-06-17 09:45:00",
          "value": "21.08"
        }
      ],
      "name": "Compu_lyz",
      "resource_alarm": {
        "critical_latest": {
          "timestamp": null,
          "timestampStr": null,
          "value": "0"
        },
        "major_latest": {
          "timestamp": null,
          "timestampStr": null,
          "value": "0"
        },
        "minor_latest": {
          "timestamp": null,
          "timestampStr": null,
          "value": "0"
        },
        "warning_latest": {
          "timestamp": null,
          "timestampStr": null,
          "value": "0"
        }
      },
      "resource_type": "ecs"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
