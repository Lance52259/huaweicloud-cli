# UpdateJobConfigurations

This API is used to update task parameters.
- This API is available only for real-time synchronization tasks from MySQL to MySQL, from MySQL to PostgreSQL, from MySQL to GaussDB Distributed, from MySQL to GaussDB Primary/Standby, from MySQL to GaussDB(DWS), from MySQL to GaussDB(for MySQL), from MySQL to Kafka, from MySQL to CSS/ES, and from MySQL to Oracle and whose status is Configuring, Full, Incremental, Full failed, Incremental failed, or Paused.

- Service: DRS (DRS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/jobs/{{job_id}}/modify-configuration`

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
  --values.[N].parameter_name
    required    string    body    Parameter name, for example, applier_thread_num and read_task_num.
  --values.[N].parameter_value
    required    string    body    Indicates the value of a parameter, for example, 20 or false.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS UpdateJobConfigurations/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS UpdateJobConfigurations/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "values": [
      {
        "parameter_name": "string",
        "parameter_value": "string"
      }
    ]
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS UpdateJobConfigurations/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 204) fields:

```text
  
    object    Missing response body.
```

## Output Examples

### Successful response example (HTTP 204)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
