# UpdatePromInstance

This API is used to modify a Prometheus instance.

- Service: AOM (AOM)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/aom/prometheus`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    required    string    header    Enterprise project ID.
    
    - To modify the instances in an enterprise project, enter the enterprise project ID.
  --prom_id
    required    string    body    ID of the Prometheus instance to be modified.
  --aggr_prometheus_info.[N].id
    optional    string    body    ID of the account for aggregation.
  --aggr_prometheus_info.[N].name
    optional    string    body    Name of the account for aggregation.
  --aggr_prometheus_info.[N].project_id
    optional    string    body    Project ID of the account for aggregation.
  --aggr_prometheus_info.[N].prometheusIds.[N]
    optional    array<string>    body    Prometheus ID list of the account for aggregation.
  --prom_limits.compactor_blocks_retention_period
    optional    string    body    Metric storage duration. Only 15, 30, 60, and 90 days are supported.
  --prom_name
    optional    string    body    Name of the target Prometheus instance. Enter 1–100 characters and do not start or end with an underscore (_) or hyphen (-). Only letters, digits, underscores, and hyphens are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM UpdatePromInstance/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM UpdatePromInstance/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "aggr_prometheus_info": [
      {
        "id": "string",
        "name": "string",
        "project_id": "string",
        "prometheusIds": [
          {}
        ]
      }
    ],
    "prom_id": "string",
    "prom_limits": {
      "compactor_blocks_retention_period": ""
    },
    "prom_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM UpdatePromInstance/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of Prometheus instances.
  prometheus.[N].prom_name
    string    Prometheus instance name. Enter 1–100 characters and do not start or end with an underscore (_) or hyphen (-). Only letters, digits, underscores, and hyphens are allowed.
  prometheus.[N].prom_id
    string    Prometheus instance ID.
  prometheus.[N].prom_type
    string    Prometheus instance type. Options:
    
    - default: default Prometheus instance.
    - ECS: Prometheus for ECS.
    - CCE: Prometheus for CCE.
    - REMOTE_WRITE: common Prometheus instance.
    - CLOUD_SERVICE: Prometheus for cloud services.
    - ACROSS_ACCOUNT: Prometheus for multi-account aggregation (not supported currently).
  prometheus.[N].prom_version
    string    Prometheus instance version.
  prometheus.[N].prom_create_timestamp
    integer    Timestamp when the Prometheus instance is created.
  prometheus.[N].prom_update_timestamp
    integer    Timestamp when the Prometheus instance is updated.
  prometheus.[N].prom_status
    string    Prometheus instance status.
  prometheus.[N].enterprise_project_id
    string    Enterprise project that the Prometheus instance belongs to.
  prometheus.[N].project_id
    string    ID of the project that the Prometheus instance belongs to.
  prometheus.[N].is_deleted_tag
    integer    Whether an instance has been deleted.
  prometheus.[N].deleted_time
    integer    Deletion time.
  prometheus.[N].prom_spec_config.remote_write_url
    string    Remote write address of the Prometheus instance.
  prometheus.[N].prom_spec_config.remote_read_url
    string    Remote read address of the Prometheus instance.
  prometheus.[N].prom_spec_config.prom_http_api_endpoint
    string    URL for calling the Prometheus instance.
  prometheus.[N].prom_spec_config.dashboard_id
    string    ID of the dashboard associated with the Prometheus instance (not used currently).
  prometheus.[N].prom_spec_config.region_id
    string    Region that the Prometheus instance belongs to.
  prometheus.[N].cce_spec_config
    string    Special configuration of the Prometheus instance in the CCE scenario.
  prometheus.[N].prom_limits.compactor_blocks_retention_period
    string    Metric storage duration. Only 15, 30, 60, and 90 days are supported.
  prometheus.[N].limits_update_time
    integer    Time when the metric storage duration was modified.
  prometheus.[N].application.app_id
    string    Application ID.
  prometheus.[N].application.app_name
    string    Application name.
  prometheus.[N].application.app_type
    string    Application source.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "prometheus": [
    {
      "deleted_time": 0,
      "enterprise_project_id": "0",
      "limits_update_time": 0,
      "project_id": "2a4***56cc***7f837***891***c1cf",
      "prom_create_timestamp": 1691718171483,
      "prom_id": "08****2a-8**b-4**5-b**1-d1********79",
      "prom_name": "aom_prometheus",
      "prom_spec_config": {
        "prom_http_api_endpoint": "aom-internal.cn-****-*.***.com:***/v1/2a4***56cc***7f837***891***c1cf/08****2a-8**b-4**5-b**1-d1********79",
        "region_id": "cn-****-*",
        "remote_read_url": "aom-internal.cn-****-*.***.com:***/v1/2a4***56cc***7f837***891***c1cf/08****2a-8**b-4**5-b**1-d1********79/api/v1/read",
        "remote_write_url": "aom-internal.cn-****-*.***.com:***/v1/2a4***56cc***7f837***891***c1cf/08****2a-8**b-4**5-b**1-d1********79/push"
      },
      "prom_type": "CCE",
      "prom_update_timestamp": 1691718171483
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.11016014",
  "error_msg": "prom instance not found",
  "trace_id": ""
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SVCSTG.AMS.4010000",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APM.00000500",
  "error_msg": "Internal Server Error",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
