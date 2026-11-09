# CreatePromInstance

This API is used to add a Prometheus instance.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v1/{{project_id}}/aom/prometheus`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    required    string    header    Region to which the Prometheus instance belongs. Generally, it is the domain name or IP address of the server bearing the REST service endpoint. This parameter varies depending on the service and region.
  --prom_name
    required    string    body    Prometheus instance name. Enter 1–100 characters and do not start or end with an underscore (_) or hyphen (-). Only letters, digits, underscores, and hyphens are allowed.
  --prom_type
    required    string    body    Prometheus instance type.
    - ECS: Prometheus for ECS
    - CCE: Prometheus for CCE
    - REMOTE_WRITE: Common Prometheus instance
    - CLOUD_SERVICE: Prometheus for cloud services
    - ACROSS_ACCOUNT: Prometheus for multi-account aggregation [(not supported currently)](tag:hws_eu,g42,sbc,OCB,ctc,cmcc,srg,hk_sbc,ctc,DT)
  --aggr_prometheus_info.[N].id
    optional    string    body    ID of the account for aggregation.
  --aggr_prometheus_info.[N].name
    optional    string    body    Name of the account for aggregation.
  --aggr_prometheus_info.[N].project_id
    optional    string    body    Project ID of the account for aggregation.
  --aggr_prometheus_info.[N].prometheusIds.[N]
    optional    array<string>    body    Prometheus ID list of the account for aggregation.
  --enterprise_project_id
    optional    string    body    Enterprise project that the Prometheus instance belongs to.
  --project_id
    optional    string    body    ID of the project that the Prometheus instance belongs to.
  --prom_version
    optional    string    body    Prometheus instance version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM CreatePromInstance/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM CreatePromInstance/v2 --skeleton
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
    "enterprise_project_id": "string",
    "project_id": "string",
    "prom_name": "string",
    "prom_type": "string",
    "prom_version": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM CreatePromInstance/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Prometheus instance type (**VPC** and **KUBERNETES** are not supported).
  prometheus.[N].prom_version
    string    Prometheus instance version.
  prometheus.[N].prom_create_timestamp
    integer    Timestamp when the Prometheus instance was created.
  prometheus.[N].prom_update_timestamp
    integer    Timestamp when the Prometheus instance was updated.
  prometheus.[N].prom_status
    string    Prometheus instance status.
  prometheus.[N].enterprise_project_id
    string    Enterprise project that the Prometheus instance belongs to.
  prometheus.[N].project_id
    string    ID of the project that the Prometheus instance belongs to.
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
