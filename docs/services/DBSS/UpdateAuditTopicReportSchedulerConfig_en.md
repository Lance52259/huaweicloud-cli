# UpdateAuditTopicReportSchedulerConfig

Modify the scheduled task configuration of a report (topic mode).

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/audit/{{instance_id}}/reports/task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    **Constraints**
    N/A
    **Range**
    The value is determined by the value of the API for querying the instance list. The value contains 32 to 64 characters.
    **Default Value**
    N/A
  --scheduler.format
    required    string    body    File type. The default value is ZIP.
  --scheduler.frequency
    required    string    body    Period
  --scheduler.id
    required    string    body    Template ID
  --scheduler.mode
    required    string    body    Scheduling mode.
  --scheduler.notice
    required    string    body    Whether to send notifications.
    - **OFF**: no
    - **ON**: yes
  --scheduler.start_time
    required    string    body    Start time
  --scheduler.status
    required    string    body    Template status
  --scheduler.topic_urn
    required    string    body    Topic URN
  --scheduler.db_ids
    optional    string    body    Database ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS UpdateAuditTopicReportSchedulerConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS UpdateAuditTopicReportSchedulerConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "scheduler": {
      "db_ids": "ytjeZgBBt8O6JSxIFIq",
      "format": "ZIP",
      "frequency": "string",
      "id": "string",
      "mode": "string",
      "notice": "string",
      "start_time": "string",
      "status": "string",
      "topic_urn": "string"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS UpdateAuditTopicReportSchedulerConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Status. The options are as follows:
    - **success**
    - **fail**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
