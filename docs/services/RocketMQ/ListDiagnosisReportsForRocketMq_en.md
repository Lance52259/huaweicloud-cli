# ListDiagnosisReportsForRocketMq

This API is used to query an instance diagnosis report list.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/rocketmq/instances/{{instance_id}}/diagnosis`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records to query.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset where the query starts.
    **Constraints**
    N/A
    **Range**
    ≥ 0
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RocketMQ ListDiagnosisReportsForRocketMq --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  diagnosis_report_list.[N].report_id
    string    **Definition**
    Report ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  diagnosis_report_list.[N].group_name
    string    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  diagnosis_report_list.[N].consumer_nums
    integer    **Definition**
    Number of consumers.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  diagnosis_report_list.[N].status
    string    **Definition**
    Status.
    **Constraints**
    N/A
    **Range**
    - **diagnosing**
    - **failed**
    - **deleted** (manually)
    - **finished**
    - **normal**: No problems found.
    - **abnormal**: Problems found.
    **Default Value**
    N/A
  diagnosis_report_list.[N].created_at
    string    **Definition**
    Creation time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  diagnosis_report_list.[N].abnormal_item_sum
    integer    **Definition**
    Number of abnormal items.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  diagnosis_report_list.[N].faulted_node_sum
    integer    **Definition**
    Number of abnormal nodes.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  total_num
    integer    **Definition**
    Number of reports.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "diagnosis_report_list": {
    "abnormal_item_sum": 0,
    "created_at": "2025-05-28 11:25:58.477",
    "faulted_node_sum": 0,
    "group_name": "test",
    "report_id": "b00a070e-75e0-4463-b53e-fbc29dcff951",
    "status": "finished"
  },
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
