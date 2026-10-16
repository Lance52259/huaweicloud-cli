# ListMessageDiagnosisReports

This API is used to query the message stack diagnosis report list.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/kafka/instances/{{instance_id}}/message-diagnosis-tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried.
```

## Examples

```bash
hcloud Kafka ListMessageDiagnosisReports --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  report_list.[N].report_id
    string    Diagnosis report ID.
  report_list.[N].status
    string    Status of a message stack diagnosis task.
    - **diagnosing**
    - **failed**
    - **deleted** (manually)
    - **finished**
    - **normal**: No problems found.
    - **abnormal**: Problems found.
  report_list.[N].begin_time
    string    Diagnosis task start time.
  report_list.[N].end_time
    string    Diagnosis task end time.
  report_list.[N].group_name
    string    Name of the consumer group being diagnosed.
  report_list.[N].topic_name
    string    Name of the topic to be diagnosed.
  report_list.[N].accumulated_partitions
    integer    Number of partitions where accumulated messages are found.
  total_num
    integer    Total number of diagnosis reports.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "report_list": [
    {
      "accumulated_partitions": 3,
      "begin_time": "2022-11-11T10:00:00.000Z",
      "end_time": "2022-11-11T10:00:00.000Z",
      "group_name": "group-test",
      "report_id": "89b202d5-1f34-4a89-af9d-698496d0b7b1",
      "status": "diagnosing",
      "topic_name": "topic-test"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
