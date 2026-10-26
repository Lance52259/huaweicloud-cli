# ListEmailRecord

Querying Email Records

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/batch-inspection/email-record`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datastore_type
    required    string    query    Datastore type. MySQL, TaurusDB, GaussDB, and MariaDB are supported.
  --end_at
    optional    integer    query    End time, which is in the format of unix_timestamp. The unit is millisecond.
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
  --send_status
    optional    integer    query    send status
  --start_at
    optional    integer    query    Start time, which is in the format of unix_timestamp. The unit is millisecond.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListEmailRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListEmailRecord --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "end_at": 1,
    "limit": 1,
    "offset": 1,
    "send_status": 1,
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListEmailRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    total
  email_record_list.[N].send_at
    integer    Send Time (Unix timestamp), in milliseconds.
  email_record_list.[N].send_status
    integer    Send Status
  email_record_list.[N].email
    string    Email
  email_record_list.[N].topic
    string    Topic Name
  email_record_list.[N].topic_urn
    string    Topic Uniform Resource Name(URN)
  email_record_list.[N].instance_health_report_list.[N].task_id
    string    Task ID
  email_record_list.[N].instance_health_report_list.[N].instance_id
    string    Instance ID
  email_record_list.[N].instance_health_report_list.[N].instance_name
    string    Instance Name
  email_record_list.[N].instance_health_report_list.[N].start_at
    integer    Diagnosis Report Start Time (Unix timestamp), in milliseconds.
  email_record_list.[N].instance_health_report_list.[N].end_at
    integer    Diagnosis Report End Time (Unix timestamp), in milliseconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "email_record_list": [
    {
      "email": "test@example.com",
      "instance_health_report_list": [
        {
          "end_at": 0,
          "instance_id": "string",
          "instance_name": "string",
          "start_at": 0,
          "task_id": "string"
        }
      ],
      "send_at": 0,
      "send_status": 0,
      "topic": "test_topic",
      "topic_urn": "urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:test_topic"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
