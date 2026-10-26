# ListJobParameters

This API is used to query task parameter configuration list.
- This API is available only for real-time synchronization tasks from MySQL to MySQL, from MySQL to PostgreSQL, from MySQL to GaussDB Distributed, from MySQL to GaussDB Primary/Standby, from MySQL to GaussDB(DWS), from MySQL to GaussDB(for MySQL), from MySQL to Kafka, from MySQL to CSS/ES, and from MySQL to Oracle and whose status is Configuring, Full, Incremental, Full failed, Incremental failed, or Paused.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/configurations`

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
  --limit
    optional    integer    query    Number of items displayed on each page. The default value is 10. The value ranges from 1 to 1000.
  --name
    optional    string    query    Query by parameter name.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be no less than 0. Default value: **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListJobParameters/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListJobParameters/v5 --skeleton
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
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListJobParameters/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  parameter_config_list.[N].name
    string    Parameter name.
  parameter_config_list.[N].value
    string    Parameter value.
  parameter_config_list.[N].default_value
    string    Default parameter value.
  parameter_config_list.[N].value_range
    string    Parameter value range. If the type is Integer, the value is **0** or **1**. If the type is Boolean, the value is **true** or **false**.
  parameter_config_list.[N].is_need_restart
    boolean    Whether the instance needs to be restarted. The value can be: The default value is **true**. The value **false** indicates the instance do not need to be restarted. The value **true** indicates the instance must be restarted.
  parameter_config_list.[N].description
    string    Parameter description.
  parameter_config_list.[N].created_at
    string    Creation time, for example, 2023-01-20T07:18:26Z.
  parameter_config_list.[N].updated_at
    string    Update time, for example, 2023-03-01T09:42:02Z.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "parameter_config_list": [
    {
      "created_at": "2020-09-01T18:50:20Z",
      "default_value": "10",
      "description": "The number of threads that write data to the target database during the full stage",
      "is_need_restart": true,
      "name": "applier_thread_num",
      "updated_at": "2020-09-01T18:50:20Z",
      "value": "20",
      "value_range": "1-512"
    },
    {
      "created_at": "2020-09-01T18:50:20Z",
      "default_value": "10",
      "description": "The number of threads reading data from the source database during the full volume stage",
      "is_need_restart": true,
      "name": "read_task_num",
      "updated_at": "2020-09-01T18:50:20Z",
      "value": "20",
      "value_range": "1-512"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
