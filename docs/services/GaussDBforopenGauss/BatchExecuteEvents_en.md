# BatchExecuteEvents

This API is used to operate events reported by EventGrid (EG). EG is a serverless event bus service provided by Huawei Cloud.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/schedule-events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --event_instances.[N].event_id
    required    string    body    **Definition**:
    Event ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --event_instances.[N].instance_id
    required    string    body    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --operation_type
    required    string    body    **Definition**:
    Event operation type.
    **Constraints**:
    N/A
    **Range**:
    cancel  execute  reservation
    **Default Value**:
    N/A
  --event_schedule_window.end_time
    optional    string    body    **Definition**:
    Log end time.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --event_schedule_window.planned_day
    optional    string    body    **Definition**:
    Planned execution date. The format is yyyy-MM-dd.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --event_schedule_window.start_time
    optional    string    body    **Definition**:
    Backup time window. Automated backups will be created during the backup time window.
    **Constraints**:
    N/A
    **Range**:
    The value cannot be left blank. It must be a valid value in the hh:mm-HH:MM format. The current time is the UTC time.    The HH value must be 1 greater than the hh value.  The values of mm and MM must be the same and must be set to 00.   Example value:    08:00-09:00  23:00-00:00   If backup_strategy in the request body is left blank, 02:00-03:00 is returned for start_time by default.
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss BatchExecuteEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss BatchExecuteEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "event_instances": [
      {
        "event_id": "string",
        "instance_id": "string"
      }
    ],
    "event_schedule_window": {
      "end_time": "string",
      "planned_day": "string",
      "start_time": "string"
    },
    "operation_type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss BatchExecuteEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].id
    string    **Definition**:
    Event ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  results.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  results.[N].job_id
    string    **Definition**:
    Job ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  results.[N].error_code
    string    **Definition**:
    Error code.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  results.[N].error_msg
    string    **Definition**:
    Error message.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  results.[N].success
    boolean    **Definition**:
    Whether the operation is successful.
    **Constraints**:
    N/A
    **Range**:
    true: successful  false: failed
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "id": "131375c299d54da989589048900e568fev01",
      "instance_id": "a2c16e6bfd3d4d28ba41091b95488618in01",
      "success": true
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
