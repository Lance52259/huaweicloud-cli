# ShowServiceEvents

This API is used to obtain service event logs, including service operation records, key actions during deployment, and deployment failure causes.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/services/{{service_id}}/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_id
    required    string    path    Service ID
  --end_time
    optional    number    query    End time for filtering events. By default, events are not filtered.
  --event_info
    optional    string    query    Event information. Only English information can be filtered `(){}';,[]<>/?！￥…& is not supported.
  --event_type
    optional    string    query    Event type. Enums:
    - **normal**: normal events
    - **abnormal**: abnormal events
  --limit
    optional    integer    query    Maximum number of records returned on each page. Default value: **1000**
  --offset
    optional    integer    query    Start page for pagination display. The default value is **0**.
  --order
    optional    string    query    Sorting order. Enums:
    - **asc**: ascending order
    - **desc**: descending order (default value)
  --sort_by
    optional    string    query    Specifies the sorting field. The default value is occur_time (event generation time).
  --start_time
    optional    number    query    Start time for filtering events. By default, events are not filtered.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ShowServiceEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ShowServiceEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "service_id": "value"
  },
  "query": {
    "end_time": 1,
    "event_info": "value",
    "event_type": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_by": "value",
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ShowServiceEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  service_name
    string    Service name
  total_count
    integer    Total number of events that meet the search criteria when no paging is performed
  service_id
    string    Service ID
  count
    integer    Number of events in the query result
  events.[N].event_type
    string    Event type. Options: 
    - **normal**: normal events
    - **abnormal**: abnormal events
  events.[N].event_info
    string    Event information, which mainly describes the the five phases of the deployment process. More information can be supplemented later. The five phases are image building, environment preparation, resource scheduling, image pulling, and model startup.
  events.[N].occur_time
    number    Time when an event occurs, in milliseconds calculated from 1970.1.1 0:0:0 UTC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 9,
  "events": [
    {
      "event_info": "start to deploy service",
      "event_type": "normal",
      "occur_time": 1562597251764
    },
    {
      "event_info": "building image for model [TF 3.0.0]",
      "event_type": "normal",
      "occur_time": 1562597251788
    },
    {
      "event_info": "model (TF 3.0.0) build image success",
      "event_type": "normal",
      "occur_time": 1562597251805
    },
    {
      "event_info": "preparing environment",
      "event_type": "normal",
      "occur_time": 1562597255744
    },
    {
      "event_info": "[TF 3.0.0] prepare environment success",
      "event_type": "normal",
      "occur_time": 1562597275915
    },
    {
      "event_info": "[TF 3.0.0] schedule resource success",
      "event_type": "normal",
      "occur_time": 1562597275921
    },
    {
      "event_info": "[TF 3.0.0] pulling model image",
      "event_type": "normal",
      "occur_time": 1562597275928
    },
    {
      "event_info": "[TF 3.0.0] pull image success",
      "event_type": "normal",
      "occur_time": 1562597332570
    },
    {
      "event_info": "[TF 3.0.0] starting model",
      "event_type": "normal",
      "occur_time": 1562597332582
    }
  ],
  "service_id": "35de3ca9-1bca-4ae7-9cb0-914f30fa7d3e",
  "service_name": "service-07085",
  "total_count": 9
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
