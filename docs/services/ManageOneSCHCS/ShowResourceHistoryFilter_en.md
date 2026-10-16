# ShowResourceHistoryFilter

Query resource running collection of an application.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{application_id}}/resource-history-collect`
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
  --filters
    required    string    query    Indicates the filter condition. The suggested value is [{start:0,end:20},{start:20,end:80},{start:80,end:100}].
  --resource_type
    required    string    query    Indicates the type of resource.
  --time
    required    string    query    Indicates the time. Valid values are last30m,last1h,last1d,last7d,last1M.
```

## Examples

1. Run `hcloud ManageOneSCHCS ShowResourceHistoryFilter --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowResourceHistoryFilter --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "filters": "value",
    "resource_type": "value",
    "time": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowResourceHistoryFilter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metric_info": [
    {
      "metric_and_count": [
        {
          "metric": "0%-20%",
          "metric_count": 2
        },
        {
          "metric": "20%-80%",
          "metric_count": 0
        },
        {
          "metric": "80%-100%",
          "metric_count": 0
        }
      ],
      "metric_name": "cpuUsage"
    },
    {
      "metric_and_count": [
        {
          "metric": "0%-20%",
          "metric_count": 1
        },
        {
          "metric": "20%-80%",
          "metric_count": 1
        },
        {
          "metric": "80%-100%",
          "metric_count": 0
        }
      ],
      "metric_name": "memoryUsage"
    },
    {
      "metric_and_count": [
        {
          "metric": "0%-20%",
          "metric_count": 0
        },
        {
          "metric": "20%-80%",
          "metric_count": 2
        },
        {
          "metric": "80%-100%",
          "metric_count": 0
        }
      ],
      "metric_name": "diskUsage"
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
