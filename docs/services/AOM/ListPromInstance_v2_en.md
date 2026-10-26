# ListPromInstance

This API is used to query a Prometheus instance.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v1/{{project_id}}/aom/prometheus`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    required    string    header    Enterprise project ID.
    - To query instances in an enterprise project, enter the enterprise project ID.
    - To query instances in all enterprise projects, enter **all_granted_eps**.
  --cce_cluster_enable
    optional    string    query    Whether to enable a CCE cluster.
  --prom_id
    optional    string    query    Prometheus instance ID. If both **prom_id** and **prom_type** exist, only **prom_id** takes effect.
  --prom_status
    optional    string    query    Prometheus instance status.
  --prom_type
    optional    string    query    Prometheus instance type (**VPC** and **KUBERNETES** are not supported).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM ListPromInstance/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM ListPromInstance/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cce_cluster_enable": "value",
    "prom_id": "value",
    "prom_status": "value",
    "prom_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM ListPromInstance/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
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
  "prometheus": [
    {
      "deleted_time": 0,
      "enterprise_project_id": "0",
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
