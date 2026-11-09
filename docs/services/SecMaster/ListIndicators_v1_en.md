# ListIndicators

This API is used to query the indicator list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/indicators/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --limit
    required    integer    body    The maximum number of records can be returned on each page for a pagination query. The value starts from 1.
  --offset
    required    integer    body    Pagination query parameter. This parameter specifies the start position of the query result. The value starts from **0**.
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    Expression content.
  --condition.conditions.[N].name
    optional    string    body    Expression name.
  --condition.logics.[N]
    optional    array<string>    body    Expression name.
  --dataclass_id
    optional    string    body    Data class ID.
  --from_date
    optional    string    body    Query start time, for example, 2024-01-20T00:00:00.000Z+0800.
  --ids.[N]
    optional    array<string>    body    Threat indicator ID.
  --sort_by
    optional    string    body    Sorting field.
  --to_date
    optional    string    body    Query end time, for example, 2024-01-26T23:59:59.999Z+0800.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListIndicators/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListIndicators/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "condition": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "name": "title"
        }
      ],
      "logics": [
        {}
      ]
    },
    "dataclass_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
    "from_date": "2024-01-20T00:00:00.000Z+0800",
    "ids": [
      {}
    ],
    "limit": 10,
    "offset": 0,
    "sort_by": "create_time",
    "to_date": "2024-01-26T23:59:59.999Z+0800"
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
hcloud SecMaster ListIndicators/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  total
    integer    Total number.
  size
    integer    Page size.
  page
    integer    Page number.
  data.[N].id
    string    Threat indicator ID.
  data.[N].name
    string    Threat indicator name.
  data.[N].data_object.indicator_type.indicator_type
    string    Indicator type.
  data.[N].data_object.indicator_type.id
    string    Indicator type ID.
  data.[N].data_object.value
    string    Value, for example, **ip**, **url**, and **domain**.
  data.[N].data_object.update_time
    string    Update time.
  data.[N].data_object.create_time
    string    Creation time.
  data.[N].data_object.environment.vendor_type
    string    Environment provider.
  data.[N].data_object.environment.domain_id
    string    Account ID.
  data.[N].data_object.environment.region_id
    string    Region ID.
  data.[N].data_object.environment.project_id
    string    Project ID.
  data.[N].data_object.data_source.source_type
    integer    Data source type. The value can be **1**, **2**, or **3**. **1**: Huawei Cloud product; **2**: Third-party products, and **3**: Your in-house products.
  data.[N].data_object.data_source.domain_id
    string    Account ID.
  data.[N].data_object.data_source.project_id
    string    Project ID.
  data.[N].data_object.data_source.region_id
    string    Region ID.
  data.[N].data_object.data_source.product_name
    string    Data source product name.
  data.[N].data_object.data_source.product_feature
    string    Data source product feature.
  data.[N].data_object.first_report_time
    string    First occurrence time.
  data.[N].data_object.is_deleted
    boolean    Whether to delete.
  data.[N].data_object.last_report_time
    string    Last occurrence time.
  data.[N].data_object.granular_marking
    integer    Granularity (confidentiality level). **1**: First discovery; **2**: Self-produced data; **3**: Purchase required; and **4**: Direct query from the external network.
  data.[N].data_object.name
    string    Name.
  data.[N].data_object.id
    string    Threat indicator ID.
  data.[N].data_object.project_id
    string    Project ID.
  data.[N].data_object.revoked
    boolean    Whether to discard.
  data.[N].data_object.status
    string    Status. The options are **Open**, **Closed**, and **Revoked**.
  data.[N].data_object.verdict
    string    Threat degree. The options are **Black**, **White**, and **Gray**.
  data.[N].data_object.workspace_id
    string    Workspace ID.
  data.[N].data_object.confidence
    integer    Confidence. Value range: 80 to 100.
  data.[N].data_object.labels
    string    Label.
  data.[N].data_object.defanged
    boolean    Whether it is invalid.
  data.[N].workspace_id
    string    Workspace ID.
  data.[N].project_id
    string    Project ID.
  data.[N].dataclass_ref.id
    string    Data class ID.
  data.[N].dataclass_ref.name
    string    Data class name.
  data.[N].create_time
    string    Creation time.
  data.[N].update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": [
    {
      "create_time": "2023-07-24T20:54:19Z+0800",
      "data_object": {
        "confidence": 80,
        "create_time": "2023-07-24T20:54:19.038Z+0800",
        "data_source": {
          "domain_id": "ac7438b990ef4a37b741004eb45e8bf4",
          "project_id": "15645222e8744afa985c93dab6341da6",
          "region_id": "xxx",
          "source_type": 1
        },
        "environment": {
          "domain_id": "ac7438b990ef4a37b741004eb45e8bf4",
          "project_id": "15645222e8744afa985c93dab6341da6",
          "region_id": "xxx",
          "vendor_type": "xxx"
        },
        "first_report_time": "2023-07-31T20:54:12.000Z+0800",
        "granular_marking": 1,
        "id": "ff61d1f8-0de4-4077-9e9b-e312f6829c6d",
        "indicator_type": {
          "id": "ac794b2dfab9fe8c0676587301a636d3",
          "indicator_type": "ipv4"
        },
        "last_report_time": "2023-07-25T20:54:15.000Z+0800",
        "name": "test",
        "project_id": "15645222e8744afa985c93dab6341da6",
        "revoked": false,
        "status": "Open",
        "update_time": "2023-07-24T20:54:19.038Z+0800",
        "value": "6.6.6.6",
        "verdict": "Black",
        "workspace_id": "d5baeef8-3e75-4e91-9826-fb208ac58987"
      },
      "dataclass_ref": {
        "id": "97ccf890-7480-31f6-a961-cf8da1f2f040",
        "name": "indicator"
      },
      "id": "ff61d1f8-0de4-4077-9e9b-e312f6829c6d",
      "update_time": "2023-07-24T20:54:19Z+0800"
    }
  ],
  "message": "",
  "page": 0,
  "size": 10,
  "total": 1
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
