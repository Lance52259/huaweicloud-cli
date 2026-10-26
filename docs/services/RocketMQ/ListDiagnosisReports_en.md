# ListDiagnosisReports

This API is used to query an instance diagnosis report list.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/diagnosis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    **Definition**
    Engine.
    **Constraints**
    N/A
    **Range**
    - **rocketmq**: RocketMQ message engine.
    - **reliability**: RocketMQ message engine alias.
    **Default Value**
    N/A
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
    optional    integer    query    **Definition**:
    Number of records to query.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --offset
    optional    integer    query    **Definition**:
    Offset where the query starts.
    **Constraints**:
    N/A
    **Range**:
    ≥ 0
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ ListDiagnosisReports --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ListDiagnosisReports --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ ListDiagnosisReports --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
    "consumer_nums": 1,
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
