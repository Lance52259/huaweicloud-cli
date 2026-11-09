# CreateIndicator

This API is used to create a threat indicator.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/indicators`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --data_object.data_source.domain_id
    required    string    body    Account ID.
  --data_object.data_source.product_feature
    required    string    body    Data source product feature.
  --data_object.data_source.product_name
    required    string    body    Data source product name.
  --data_object.data_source.project_id
    required    string    body    Project ID.
  --data_object.data_source.region_id
    required    string    body    Region ID.
  --data_object.data_source.source_type
    required    integer    body    Data asset type. Value range: **1**: SecMaster; **2**: HSS; **3**: Compass; **4**: third-party product; and **5**: tenant private product.
  --data_object.defanged
    required    boolean    body    Invalid or not.
  --data_object.environment.domain_id
    required    string    body    Account ID.
  --data_object.environment.project_id
    required    string    body    Project ID.
  --data_object.environment.region_id
    required    string    body    Region ID.
  --data_object.environment.vendor_type
    required    string    body    Environment provider.
  --data_object.first_report_time
    required    string    body    First occurrence time.
  --data_object.granular_marking
    required    string    body    Granularity (confidentiality level). **1**: First discovery; **2**: Self-produced data; **3**: Purchase required; and **4**: Direct query from the external network.
  --data_object.indicator_type.id
    required    string    body    Indicator type ID.
  --data_object.indicator_type.indicator_type
    required    string    body    Threat indicator type.
  --data_object.name
    required    string    body    Threat indicator name.
  --data_object.value
    required    string    body    Value.
  --data_object.verdict
    required    string    body    Threat level.
  --data_object.workspace_id
    required    string    body    Workspace ID.
  --data_object.confidence
    optional    integer    body    Confidence.
  --data_object.create_time
    optional    string    body    Creation time.
  --data_object.id
    optional    string    body    Threat indicator ID.
  --data_object.labels
    optional    string    body    Tag.
  --data_object.last_report_time
    optional    string    body    Last occurrence time.
  --data_object.project_id
    optional    string    body    Project ID.
  --data_object.status
    optional    string    body    Status.
  --data_object.update_time
    optional    string    body    Update time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateIndicator/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateIndicator/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_object": {
      "confidence": 4,
      "create_time": "2021-01-30T23:00:00Z+0800",
      "data_source": {
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "product_feature": "test",
        "product_name": "test",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "source_type": 3
      },
      "defanged": true,
      "environment": {
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "vendor_type": "MyXXX"
      },
      "first_report_time": "2021-01-30T23:00:00Z+0800",
      "granular_marking": "1",
      "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
      "indicator_type": {
        "id": "ab814b2dfab9fe8c0676587301a636d3",
        "indicator_type": "indicator_type"
      },
      "labels": "OPEN",
      "last_report_time": "2021-01-30T23:00:00Z+0800",
      "name": "Threat indicator name.",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "status": "OPEN",
      "update_time": "2021-01-30T23:00:00Z+0800",
      "value": "{}",
      "verdict": "BLACK",
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
    }
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateIndicator/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  data.id
    string    Threat indicator ID.
  data.name
    string    Threat indicator name.
  data.data_object.indicator_type.indicator_type
    string    Indicator type.
  data.data_object.indicator_type.id
    string    Indicator type ID.
  data.data_object.value
    string    Value, for example, **ip**, **url**, and **domain**.
  data.data_object.update_time
    string    Update time.
  data.data_object.create_time
    string    Creation time.
  data.data_object.environment.vendor_type
    string    Environment provider.
  data.data_object.environment.domain_id
    string    Account ID.
  data.data_object.environment.region_id
    string    Region ID.
  data.data_object.environment.project_id
    string    Project ID.
  data.data_object.data_source.source_type
    integer    Data source type. The value can be **1**, **2**, or **3**. **1**: Huawei Cloud product; **2**: Third-party products, and **3**: Your in-house products.
  data.data_object.data_source.domain_id
    string    Account ID.
  data.data_object.data_source.project_id
    string    Project ID.
  data.data_object.data_source.region_id
    string    Region ID.
  data.data_object.data_source.product_name
    string    Data source product name.
  data.data_object.data_source.product_feature
    string    Data source product feature.
  data.data_object.first_report_time
    string    First occurrence time.
  data.data_object.is_deleted
    boolean    Whether to delete.
  data.data_object.last_report_time
    string    Last occurrence time.
  data.data_object.granular_marking
    integer    Granularity (confidentiality level). **1**: First discovery; **2**: Self-produced data; **3**: Purchase required; and **4**: Direct query from the external network.
  data.data_object.name
    string    Name.
  data.data_object.id
    string    Threat indicator ID.
  data.data_object.project_id
    string    Project ID.
  data.data_object.revoked
    boolean    Whether to discard.
  data.data_object.status
    string    Status. The options are **Open**, **Closed**, and **Revoked**.
  data.data_object.verdict
    string    Threat degree. The options are **Black**, **White**, and **Gray**.
  data.data_object.workspace_id
    string    Workspace ID.
  data.data_object.confidence
    integer    Confidence. Value range: 80 to 100.
  data.data_object.labels
    string    Label.
  data.data_object.defanged
    boolean    Whether it is invalid.
  data.workspace_id
    string    Workspace ID.
  data.project_id
    string    Project ID.
  data.dataclass_ref.id
    string    Data class ID.
  data.dataclass_ref.name
    string    Data class name.
  data.create_time
    string    Creation time.
  data.update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "create_time": "2023-07-24T20:54:19Z+0800",
    "data_object": {
      "confidence": 4,
      "create_time": "2021-01-30T23:00:00Z+0800",
      "data_source": {
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "product_feature": "test",
        "product_name": "test",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "source_type": 1
      },
      "defanged": false,
      "environment": {
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "vendor_type": "demo_vendor"
      },
      "first_report_time": "2021-01-30T23:00:00Z+0800",
      "granular_marking": "1",
      "indicator_type": {
        "id": "909494e3-558e-xxxxxx-07a8e18ca6xxx",
        "indicator_type": "ipv4"
      },
      "labels": "test",
      "last_report_time": "2021-01-30T23:00:00Z+0800",
      "name": "demo_indicator_name",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "status": "Open",
      "update_time": "2021-01-30T23:00:00Z+0800",
      "value": "6.6.6.6",
      "verdict": "Black",
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
    },
    "dataclass_ref": {
      "id": "97ccf890-7480-31f6-a961-cf8da1f2f040",
      "name": "indicator"
    },
    "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
    "update_time": "2023-07-24T20:54:19Z+0800"
  },
  "message": "message"
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
