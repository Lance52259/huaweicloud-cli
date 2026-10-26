# ListJobHistoryParameters

This API is used to query the change history of task parameters.
- This API is available only for real-time synchronization tasks from MySQL to MySQL, from MySQL to PostgreSQL, from MySQL to GaussDB Distributed, from MySQL to GaussDB Primary/Standby, from MySQL to GaussDB(DWS), from MySQL to GaussDB(for MySQL), from MySQL to Kafka, from MySQL to CSS/ES, and from MySQL to Oracle and whose status is Configuring, Full, Incremental, Full failed, Incremental failed, or Paused.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/configuration-histories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --begin_time
    optional    string    query    Start time (UTC), for example, 2020-09-01T18:50:20Z.
  --end_time
    optional    string    query    End time (UTC), for example, 2020-09-01T19:50:20Z.
  --limit
    optional    integer    query    Number of items displayed on each page. The default value is 10. The value ranges from 1 to 1000.
  --name
    optional    string    query    Parameter name.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be no less than 0. Default value: **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListJobHistoryParameters/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListJobHistoryParameters/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListJobHistoryParameters/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of historical records.
  parameter_history_config_list.[N].name
    string    Parameter name.
  parameter_history_config_list.[N].old_value
    string    Old parameter value.
  parameter_history_config_list.[N].new_value
    string    New parameter value.
  parameter_history_config_list.[N].is_update_success
    boolean    Update result. **true**: The operation is successful. **false**: The operation failed.
  parameter_history_config_list.[N].is_applied
    boolean    Indicates whether the parameter has been applied. true: applied; false: not applied
  parameter_history_config_list.[N].update_time
    string    Time when a parameter is changed.
  parameter_history_config_list.[N].apply_time
    string    Time when a parameter is applied.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "parameter_history_config_list": [
    {
      "apply_time": "2020-09-01T18:50:20Z",
      "is_applied": "true",
      "is_update_success": true,
      "name": "strapplier_thread_numing",
      "new_value": "20",
      "old_value": "10",
      "update_time": "2020-09-01T18:50:20Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
