# ListV2TagResources

Query resource list by tags. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/{{project_id}}/{{resource_type}}/resource-instances/filter`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    **Parameter Description**: Endpoint engine type list.
    **Constraints**: Cannot be empty.
    **Value Range**: 
      - aidatalake-workspace: Workspace.
      - aidatalake-endpoint-ray: Ray engine endpoint.
      - aidatalake-endpoint-aura: Aura engine endpoint.
      - aidatalake-endpoint-spark: Spark engine endpoint.
      - aidatalake-endpoint-flink: Flink engine endpoint.
      - aidatalake-compute: Compute resource.
    **Default Value**: N/A.
  --engine_types
    optional    array    query    **Parameter Description**: Endpoint engine type list.
    **Constraints**: N/A.
    **Value Range**: 
      - AuraJob: AuraJob engine.
      - SparkSql: SparkSql engine.
      - SparkJob: SparkJob engine.
      - FlinkJob: FlinkJob engine.
      - AuraJobV2: AuraJobV2 engine.
      - RayCluster: RayCluster engine.
      - RayJob: RayJob engine.
      - RayService: RayService engine.
    **Default Value**: N/A.
  --limit
    optional    integer    query    **Parameter Description**: Query record count.
    **Constraints**: N/A.
    **Value Range**: 1~1000。
    **Default Value**: 1000。
  --offset
    optional    integer    query    **Parameter Description**: Offset, indicating to start querying from this offset.
    **Constraints**: N/A.
    **Value Range**: 0~1000000000。
    **Default Value**: 0。
  --matches.[N].key
    optional    string    body    **Parameter Description**: Fixed dictionary value.
    **Constraints**: N/A.
    **Value Range**: resource_name, indicates resource name.
    **Default Value**: resource_name。
  --matches.[N].value
    optional    string    body    **Parameter Description**: Prefix matching value based on the field corresponding to "key".
    **Constraints**: Maximum 255 characters.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --sys_tags.[N].key
    optional    string    body    **Parameter Description**: System tag key.
    **Constraints**: N/A.
    **Value Range**: _sys_enterprise_project_id，Enterprise project ID.
    **Default Value**: N/A.
  --sys_tags.[N].values.[N]
    optional    array<string>    body    **Parameter Description**: System tag value. Enterprise project ID, for how to obtain, see[Obtain enterprise project ID](aidatalake_02_0042.xml)。
    **Constraints**: N/A.
    **Value Range**: Length is 0-255 characters.
    **Default Value**: N/A.
  --tags.[N].key
    optional    string    body    **Parameter Description**: Resource tag key.
    **Constraints**: N/A.
    **Value Range**: Length is 1-128 characters.
    **Default Value**: N/A.
  --tags.[N].values.[N]
    optional    array<string>    body    **Parameter Description**: Resource tag value.
    **Constraints**: N/A.
    **Value Range**: Length is 0-255 characters.
    **Default Value**: N/A.
  --without_any_tag
    optional    boolean    body    **Parameter Description**: Does not contain any tags.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Query resources that do not contain any tags, ignoring the "tags" filter field.
      - false: This condition does not take effect, i.e. returns all resources or filters by "tags", "matches", etc.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListV2TagResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListV2TagResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "resource_name",
        "value": "value"
      }
    ],
    "sys_tags": [
      {
        "key": "_sys_enterprise_project_id",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "tag_key",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": false
  },
  "path": {
    "project_id": "value",
    "resource_type": "aidatalake-workspace"
  },
  "query": {
    "engine_types": [
      "value1"
    ],
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListV2TagResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    **Parameter Description**: Tag resource ID.
    **Value Range**: Length does not exceed 64 characters.
  resources.[N].resource_detail
    object    **Parameter Description**: Tag resource details. Resource object, for extension. Default is empty.
  resources.[N].resource_name
    string    **Parameter Description**: Tag resource name.
    **Value Range**: N/A.
  resources.[N].tags.[N].key
    string    **Parameter Description**: Resource tag key.
    **Constraints**: N/A.
    **Value Range**: Length 1-128 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  resources.[N].tags.[N].value
    string    **Parameter Description**: Resource tag value.
    **Constraints**: N/A.
    **Value Range**: Length 0-255 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  resources.[N].sys_tags.[N].key
    string    **Parameter Description**: System tag key.
    **Constraints**: N/A.
    **Value Range**: _sys_enterprise_project_id，Enterprise project ID.
    **Default Value**: N/A.
  resources.[N].sys_tags.[N].value
    string    **Parameter Description**: System tag value. Enterprise project ID, for how to obtain, see[Obtain enterprise project ID](aidatalake_02_0042.xml)。
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters.
    **Default Value**: N/A.
  total_count
    integer    **Parameter Description**: Resource instance total count.
    **Value Range**: 0~2147483647。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": {},
      "resource_id": "01049549-82cd-4b2b-9733-ddb94350c125",
      "resource_name": "resource_name",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "01049549-82cd-4b2b-9733-ddb94350c125"
        }
      ],
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### Error response example (HTTP 408)

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
