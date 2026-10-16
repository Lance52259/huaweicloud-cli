# ShowDataStoreFlavorDetail

Query specifications supported by a specified engine.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/datastore/{{datastore_id}}/flavors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datastore_id
    required    string    path    **Parameter Explanation**:
    Engine type ID.
    **Constraints**:
    Not involved.
    **Value Range**:
    Elasticsearch: cf7e2c8f-096c-4fcf-b174-1ebe060679fb.
    Opensearch: 07ec9f86-ec2f-49e7-8913-373003aedf32.
    Logstash: 575276bb-87e5-4e18-8e1e-e748d8ad3a06.
    **Default Value**:
    Not involved.
  --datastore_version_id
    optional    string    query    **Parameter Explanation**:
    Engine type ID.
    **Constraints**:
    Not involved.
    **Value Range**:
    Elasticsearch 7.10.2: 01f53413-0a58-4b0c-848a-f625846bae23.
    Opensearch 2.19.0: 11a9df5c-711f-496c-866d-a4521c179671.
    Logstash 7.10.0: f5609cf0-3514-49ef-87db-a3df2858a46f.
    **Default Value**:
    Not involved.
```

## Examples

```bash
hcloud CSS ShowDataStoreFlavorDetail/v1 --cli-profile=profileName --project_id=value --datastore_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Parameter Explanation**:
    Engine type ID.
    **Value Range**:
    Not involved.
  dbname
    string    **Parameter Explanation**:
    Engine name.
    **Value Range**:
    Not involved.
  versions.[N].id
    string    **Parameter Explanation**:
    Version ID.
    **Value Range**:
    Not involved.
  versions.[N].name
    string    **Parameter Explanation**:
    Version name.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].cpu
    integer    **Parameter Explanation**:
    Number of CPU cores for the instance.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].ram
    integer    **Parameter Explanation**:
    Memory size of the instance. Unit: GB.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].name
    string    **Parameter Explanation**:
    Specification name.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].region
    string    **Parameter Explanation**:
    Region supported by the node specification.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].typename
    string    **Parameter Explanation**:
    Node type name.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].diskrange
    string    **Parameter Explanation**:
    Hard disk capacity range of the instance. Unit: GB.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].condOperationStatus
    string    **Parameter Explanation**:
    This parameter is a region-level configuration. If a specific AZ is not configured in the condOperationAz parameter, this parameter's value is used by default.
    **Value Range**:
    - normal: Commercially available.
    - sellout: Sold out.
  versions.[N].flavors.[N].condOperationAz
    string    **Parameter Explanation**:
    This parameter is an AZ-level configuration. If a specific AZ is not configured in this parameter, the value of the condOperationAz parameter is used by default. The configuration format is "az(xx)". (xx) must contain the flavor status for the specific AZ; if left empty, it is an invalid configuration. The value range for the status is the same as for the condOperationStatus parameter.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].localdisk
    string    **Parameter Explanation**:
    Whether it is a local disk.
    **Value Range**:
    - true: Local disk.
    - false: Non-local disk.
  versions.[N].flavors.[N].flavorTypeCn
    string    **Parameter Explanation**:
    Chinese specification category.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].flavorTypeEn
    string    **Parameter Explanation**:
    English specification category.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].edge
    boolean    **Parameter Explanation**:
    Whether it is an edge zone specification.
    **Value Range**:
    - true: Edge zone specification.
    - false: General specification.
  versions.[N].flavors.[N].str_id
    string    **Parameter Explanation**:
    Specification ID.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].isAllowHttps
    boolean    **Parameter Explanation**:
    Whether the node type supports HTTPS protocol access.
    **Value Range**:
    Not involved.
  modelList.totalSize
    integer    **Parameter Explanation**：
    Model Number
    **Value Range**：
    Not involved
  modelList.models.[N].id
    string    **Parameter Explanation**：
    Model ID
    **Value Range**：
    Not involved
  modelList.models.[N].name
    string    **Parameter Explanation**：
    Model Name
    **Value Range**：
    Not involved
  modelList.models.[N].datastore_type
    string    **Parameter Explanation**：
    Model Type
    **Value Range**：
    Not involved
  modelList.models.[N].datastore_version
    string    **Parameter Explanation**：
    Model Version
    **Value Range**：
    Not involved
  modelList.models.[N].is_text_model
    string    **Parameter Explanation**：
    Text model
    **Value Range**：
    Not involved
  modelList.models.[N].model_version_id
    string    **Parameter Explanation**：
    Model version ID.
    **Value Range**：
    Not involved
  modelList.models.[N].desc
    string    **Parameter Explanation**：
    Model Description
    **Value Range**：
    Not involved
  modelList.models.[N].language
    string    **Parameter Explanation**：
    Model Language
    **Value Range**：
    Not involved
  modelList.models.[N].arch_type
    string    **Parameter Explanation**：
    Model Specifications
    **Value Range**：
    Not involved
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dbname": "string",
  "id": "string",
  "modelList": {
    "models": [
      {
        "arch_type": "string",
        "datastore_type": "string",
        "datastore_version": "search-plan",
        "desc": "string",
        "id": "string",
        "is_text_model": "string",
        "language": "chinese",
        "model_version_id": "string",
        "name": "string"
      }
    ],
    "totalSize": 1
  },
  "versions": [
    {
      "flavors": [
        {
          "condOperationAz": "string",
          "condOperationStatus": "string",
          "cpu": 0,
          "diskrange": "string",
          "edge": true,
          "flavorTypeCn": "string",
          "flavorTypeEn": "string",
          "isAllowHttps": true,
          "localdisk": "string",
          "name": "string",
          "ram": 0,
          "region": "string",
          "str_id": "string",
          "typename": "string"
        }
      ],
      "id": "string",
      "name": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
