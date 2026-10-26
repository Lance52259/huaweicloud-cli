# BatchSearchMetricHits

This API is used to batch query metrics.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/metrics/hits`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --cache
    optional    boolean    query    Whether to enable the cache. The default value is **true**. **false**: The cache is disabled.
  --timespan
    optional    string    query    The time range for querying metrics. The format is ISO 8601, for example, 2007-03-01T13:00:00Z/2008-05-11T15:30:00Z, 2007-03-01T13:00:00Z/P1Y2M10DT2H30M, or P1Y2M10DT2H30M/2008-05-11T15:30:00Z.
  --metric_ids.[N]
    required    array<string>    body    The ID list of the metrics to be queried. For details about how to obtain the existing metrics, see the related information in the appendix.
  --field_ids.[N]
    optional    array<string>    body    Metric card ID list.
  --interactive_params.[N].{*}
    optional    string    body    Parameter mappings
  --params.[N].{*}
    optional    string    body    Parameter mappings.
  --workspace_ids.[N]
    optional    array<string>    body    Workspace list. This parameter is mandatory when the data from multiple workspaces can be obtained for metrics.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster BatchSearchMetricHits/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster BatchSearchMetricHits/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "field_ids": [
      {}
    ],
    "interactive_params": [
      {
        "{*}": "value"
      }
    ],
    "metric_ids": [
      {}
    ],
    "params": [
      {
        "{*}": "value"
      }
    ],
    "workspace_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "cache": true,
    "timespan": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster BatchSearchMetricHits/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].metric_id
    string    Metric ID.
  [N].result.labels.[N]
    array<string>    Title of the metric query result table.
  [N].result.datarows.[N].[N]
    array<object>    Result table.
  [N].result.effective_column
    string    Effective column. If this parameter is specified, the specified column is used as the metric data result.
  [N].metric_format.[N].data
    string    Data format.
  [N].metric_format.[N].display
    string    Display format.
  [N].metric_format.[N].display_param.{*}
    string    Display parameters.
  [N].metric_format.[N].data_param.{*}
    string    Data parameters.
  [N].log_msg
    string    Result log information.
  [N].status
    string    Query result status. The options are as follows: 
    **SUCCESS**: The query is successful.
    **FAILED**: The query fails. **FALLBACK**: The default value is used.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "metric_id": "1f0f5e29-5a92-17a5-2c16-5f37c6dc109c",
    "result": {
      "datarows": [
        [
          {}
        ]
      ],
      "effective_column": "0:1",
      "labels": [
        "label1"
      ]
    },
    "status": "SUCCESS"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
