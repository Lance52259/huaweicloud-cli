# ListInstanceCompliant

This API is used to obtaining node compliance reports by page.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/patch/instance/compliant`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --cce_info_id
    optional    string    query    CCE cluster information ID
  --compliant_status
    optional    string    query    Compliance status
    - non_ compliant: non-compliant
    - compliant: compliant
  --eip
    optional    string    query    Elastic IP address
  --enterprise_project_id
    optional    string    query    Enterprise project ID
  --group
    optional    string    query    Group
  --instance_id
    optional    string    query    ECS instance ID
  --ip
    optional    string    query    Internal network IP address
  --limit
    optional    integer    query    Number of records on each page
  --name
    optional    string    query    Name
  --offset
    optional    integer    query    Offset
  --operating_system
    optional    string    query    OS. The options are listed as follows:
    - HuaweiCloudEulerOS
    - CentOS
    - EulerOS
  --order_id
    optional    string    query    Service ticket ID
  --region
    optional    string    query    Region
  --report_scene
    optional    string    query    Report scenario. The options are listed as follows:
    - CCE
    - ECS
  --sort_dir
    optional    string    query    Sorting.
    -asc: The query results are displayed in ascending order.
    -desc: The query results are displayed in the descending order.
  --sort_key
    optional    string    query    Sorting field
    - report_time: report time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListInstanceCompliant --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListInstanceCompliant --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "cce_info_id": "value",
    "compliant_status": "value",
    "eip": "value",
    "enterprise_project_id": "value",
    "group": "value",
    "instance_id": "value",
    "ip": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "operating_system": "value",
    "order_id": "value",
    "region": "value",
    "report_scene": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListInstanceCompliant --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of records
  instance_compliant.[N].compliant_summary.compliant_count
    integer    Number of compliant patches
  instance_compliant.[N].compliant_summary.severity_summary.critical_count
    integer    Number of major compliance reports
  instance_compliant.[N].compliant_summary.severity_summary.high_count
    integer    Number of high compliance reports
  instance_compliant.[N].compliant_summary.severity_summary.informational_count
    integer    Number of informational compliance reports
  instance_compliant.[N].compliant_summary.severity_summary.low_count
    integer    Number of low compliance reports
  instance_compliant.[N].compliant_summary.severity_summary.medium_count
    integer    Number of medium compliance reports
  instance_compliant.[N].compliant_summary.severity_summary.unspecified_count
    integer    Number of unspecified compliance reports
  instance_compliant.[N].non_compliant_summary.non_compliant_count
    integer    Number of non-compliant patches
  instance_compliant.[N].non_compliant_summary.severity_summary.critical_count
    integer    Number of major compliance reports
  instance_compliant.[N].non_compliant_summary.severity_summary.high_count
    integer    Number of high compliance reports
  instance_compliant.[N].non_compliant_summary.severity_summary.informational_count
    integer    Number of informational compliance reports
  instance_compliant.[N].non_compliant_summary.severity_summary.low_count
    integer    Number of low compliance reports
  instance_compliant.[N].non_compliant_summary.severity_summary.medium_count
    integer    Number of medium compliance reports
  instance_compliant.[N].non_compliant_summary.severity_summary.unspecified_count
    integer    Number of unspecified compliance reports
  instance_compliant.[N].execution_summary.order_id
    string    Service ticket ID
  instance_compliant.[N].execution_summary.job_id
    string    Script execution ID
  instance_compliant.[N].execution_summary.report_time
    integer    Reporting time
  instance_compliant.[N].id
    string    id
  instance_compliant.[N].enterprise_project_id
    string    Enterprise project ID
  instance_compliant.[N].name
    string    Node Name
  instance_compliant.[N].instance_id
    string    Node ID
  instance_compliant.[N].node_id
    string    CCE cluster node ID
  instance_compliant.[N].ip
    string    Node IP address
  instance_compliant.[N].eip
    string    Elastic IP address
  instance_compliant.[N].region
    string    Region
  instance_compliant.[N].group
    string    Group
  instance_compliant.[N].report_scene
    string    Reporting scenario (CCE and ECS)
  instance_compliant.[N].cce_info_id
    string    CCE cluster information ID
  instance_compliant.[N].status
    string    Compliance status
  instance_compliant.[N].baseline_id
    string    Baseline ID
  instance_compliant.[N].baseline_name
    string    Baseline name
  instance_compliant.[N].rule_type
    string    Baseline rule type
  instance_compliant.[N].operating_system
    string    OS
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "instance_compliant": [
    {
      "baseline_id": "JX-f2d85e2554f7385cbbf2c23a01f41",
      "baseline_name": "COC-EulerOSDefaultPatchBaseline",
      "compliant_summary": {
        "compliant_count": 264,
        "severity_summary": {
          "critical_count": 0,
          "high_count": 0,
          "informational_count": 0,
          "low_count": 0,
          "medium_count": 0,
          "unspecified_count": 264
        }
      },
      "enterprise_project_id": "string",
      "execution_summary": {
        "job_id": "string",
        "order_id": "string",
        "report_time": 1715308575000
      },
      "id": "string",
      "instance_id": "string",
      "ip": "string",
      "name": "string",
      "node_id": "",
      "non_compliant_summary": {
        "non_compliant_count": 204,
        "severity_summary": {
          "critical_count": 0,
          "high_count": 0,
          "informational_count": 0,
          "low_count": 0,
          "medium_count": 0,
          "unspecified_count": 0
        }
      },
      "operating_system": "EulerOS",
      "region": "string",
      "report_scene": "ECS",
      "rule_type": "standard",
      "status": "non_compliant"
    }
  ]
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
