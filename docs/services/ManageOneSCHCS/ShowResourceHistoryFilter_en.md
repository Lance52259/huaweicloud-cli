# ShowResourceHistoryFilter

Query resource running collection of an application.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{application_id}}/resource-history-collect`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ShowResourceHistoryFilter --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowResourceHistoryFilter --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ShowResourceHistoryFilter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
