# ListV2Endpoints

List Endpoints under workspaces list. Users can use this API to list endpoints under the specified workspace list, supporting filtering by name, ID, etc., supports pagination. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/endpoints`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --compute_id
    optional    string    query    **Parameter Description**: Compute resource ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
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
    optional    integer    query    **Parameter Description**: Specifies the maximum number of items returned per page.
    **Constraints**: N/A.
    **Value Range**: 1~100。
    **Default Value**: 10。
  --name
    optional    string    query    **Parameter Description**: Endpoint name, exact query.
    **Constraints**: N/A.
    **Value Range**: Length is 1-63 characters, following RFC 1035 specification, supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number.
    **Default Value**: N/A.
  --offset
    optional    integer    query    **Parameter Description**: Offset, indicating to start querying from this offset.
    **Constraints**: N/A.
    **Value Range**: 0~1000000000。
    **Default Value**: 0。
  --storage_id
    optional    string    query    **Parameter Description**: Storage resource ID, if not passed queries all storage operations record。
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --tags
    optional    array    query    **Parameter Description**: Tag filter conditions, supports multiple tags.
    **Constraints**: Maximum 10 tags.
    **Value Range**: Format is key#value1,value2, multiple values separated by commas.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListV2Endpoints --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListV2Endpoints --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "compute_id": "value",
    "engine_types": [
      "value1"
    ],
    "limit": 1,
    "name": "value",
    "offset": 1,
    "storage_id": "value",
    "tags": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListV2Endpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Parameter Description**: Total record count.
    **Value Range**: Integer greater than or equal to 0.
  endpoints.[N].id
    string    **Parameter Description**: Endpoint ID.
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens.
  endpoints.[N].id
    string    **Parameter Description**: Endpoint ID.
    **Value Range**: Length is 1-64 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  endpoints.[N].name
    string    **Parameter Description**: Endpoint name.
    **Value Range**: Length is 1-63 characters, following RFC 1035 specification, supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number.
  endpoints.[N].name
    string    **Parameter Description**: Endpoint name.
    **Value Range**: Length is 1-63 characters, following RFC 1035 specification, supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number.
  endpoints.[N].display_name
    string    **Parameter Description**: Endpoint display name.
    **Value Range**: Length is 1-63 characters, supports lowercase letters, numbers, hyphens, and Chinese characters.
  endpoints.[N].display_name
    string    **Parameter Description**: Endpoint display name.
    **Value Range**: Length is 1-63 characters, supports letters, numbers, hyphens, and Chinese characters.
  endpoints.[N].description
    string    **Parameter Description**: Resource description information.
    **Value Range**: Length is 0-1000 characters, supports Chinese characters, English letters, numbers and special characters.
  endpoints.[N].description
    string    **Parameter Description**: Resource description information.
    **Value Range**: Does not allow exclamation marks, less-than signs, greater-than signs, equals signs, ampersand signs, double quotes, or single quotes. Character length is0~1000characters.
  endpoints.[N].status
    string    **Parameter Description**: Endpoint status.
    **Constraints**: N/A.
    **Value Range**: 
      - CREATING: Creating.
      - RUNNING: Running.
      - CREATE_FAILED: Creation failed.
      - DELETING: Deleting.
      - DELETED: Deleted.
      - UPDATING: Updating.
      - UPDATE_FAILED: Update failed.
      - DELETE_FAILED: Deletion failed.
      - FROZEN：Frozen.
      - TRIAL_ENDED: Trial ended.
      - ON_DEMAND_FROZEN: On-demand frozen.
    **Default Value**: N/A.
  endpoints.[N].status
    string    **Parameter Description**: Endpoint status.
    **Value Range**: 
      - CREATING: Creating.
      - RUNNING: Running.
      - CREATE_FAILED: Creation failed.
      - DELETING: Deleting.
      - DELETED: Deleted.
      - UPDATING: Updating.
      - UPDATE_FAILED: Update failed.
      - DELETE_FAILED: Deletion failed.
      - FROZEN：Frozen.
      - TRIAL_ENDED: Trial ended.
      - ON_DEMAND_FROZEN: On-demand frozen.
  endpoints.[N].engine
    object    **Parameter Description**: Engine configuration.
  endpoints.[N].capacity
    string    **Parameter Description**: Compute resource capacity configuration.
  endpoints.[N].capacity.[N].type
    string    **Parameter Description**: Resource type.
    **Constraints**: N/A.
    **Value Range**: 
      - CPU: CPU resource.
      - GPU: GPU resource.
      - NPU: NPU resource.
    **Default Value**: N/A.
  endpoints.[N].capacity.[N].maximum_capacity
    integer    **Parameter Description**: Resource count.
    **Constraints**: N/A.
    **Value Range**: 1~10000。
    **Default Value**: N/A.
  endpoints.[N].capacity.[N].minimum_capacity
    integer    **Parameter Description**: Minimum resource count.
    **Constraints**: N/A.
    **Value Range**: 0-10000, less than or equal to maximum_capacity。
    **Default Value**: N/A.
  endpoints.[N].capacity.[N].spec_code
    string    **Parameter Description**: Resource specification.
    **Constraints**: Update Endpoint, this parameter cannot be changed, required for reserved resource and hybrid mode endpoints.
    **Value Range**: Length is 1-64 characters.
    **Default Value**: N/A.
  endpoints.[N].capacity.[N].use_ondemand_resource
    boolean    **Parameter Description**: Whether capacity uses elastic resources.
    **Constraints**: Update Endpoint, this parameter cannot be changed.
    **Value Range**: 
      - true: Uses elastic resources.
      - false: Does not use elastic resources.
    **Default Value**: false。
  endpoints.[N].resource_type
    string    **Parameter Description**: Resource usage mode.
    **Value Range**: 
      - RESERVED: Reserved resources.
      - ONDEMAND: On-demand elastic.
      - HYBRID: Hybrid mode.
  endpoints.[N].resource_type
    string    **Parameter Description**: Resource usage mode.
    **Constraints**: N/A.
    **Value Range**: 
      - RESERVED: Reserved resources.
      - ONDEMAND: On-demand elastic.
      - HYBRID: Hybrid mode.
    **Default Value**: N/A.
  endpoints.[N].create_time
    string    -
  endpoints.[N].create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  endpoints.[N].update_time
    string    -
  endpoints.[N].update_time
    string    **Parameter Description**: Resource update time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  endpoints.[N].compute_id
    string    -
  endpoints.[N].compute_id
    string    **Parameter Description**: Compute resource ID.
    **Value Range**: Length is 36 characters, combination of English letters, numbers and hyphens.
  endpoints.[N].credential
    string    **Parameter Description**: Endpoint-level user agency name, used for endpoint storage configuration permission authentication, and as the default agency when running jobs.
  endpoints.[N].credential.agency_name
    string    **Parameter Description**: Endpoint-level user agency name, used for endpoint storage configuration permission authentication, and as the default agency when running jobs.
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters.
    **Default Value**: N/A.
  endpoints.[N].creator
    string    **Parameter Description**: Resource owner information.
  endpoints.[N].creator.domain_name
    string    **Parameter Description**: Tenant name.
    **Value Range**: Length is 1-64 characters.
  endpoints.[N].creator.domain_id
    string    **Parameter Description**: Tenant ID.
    **Value Range**: Length is 1-64 characters.
  endpoints.[N].creator.user_name
    string    **Parameter Description**: User name.
    **Value Range**: Length is 1-64 characters.
  endpoints.[N].creator.user_id
    string    **Parameter Description**: User ID.
    **Value Range**: Length is 1-64 characters.
  endpoints.[N].tags.[N].key
    string    **Parameter Description**: Resource tag key.
    **Constraints**: N/A.
    **Value Range**: Length 1-128 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  endpoints.[N].tags.[N].value
    string    **Parameter Description**: Resource tag value.
    **Constraints**: N/A.
    **Value Range**: Length 0-255 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  endpoints.[N].error
    string    **Parameter Description**: Text message content returned on failure, including error code and error description.
  endpoints.[N].error.error_code
    string    **Parameter Description**: Error code when status is failed.
    **Value Range**: Length is0~36characters.
  endpoints.[N].error.error_msg
    string    **Parameter Description**: Error when status is failed message.
    **Value Range**: Length is 0-1024 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoints": [
    {
      "capacity": {},
      "compute_id": {},
      "create_time": {},
      "creator": {
        "domain_id": "string",
        "domain_name": "string",
        "user_id": "string",
        "user_name": "string"
      },
      "credential": {
        "agency_name": ""
      },
      "description": {},
      "display_name": {},
      "engine": {},
      "error": {
        "error_code": "string",
        "error_msg": "string"
      },
      "id": {},
      "name": {},
      "resource_type": {},
      "status": {},
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "update_time": {}
    }
  ],
  "total": 0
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
### Error response example (HTTP 404)

```json
{
  "error_code": "AIDataLake.00010009",
  "error_msg": "No resources found.",
  "solution_msg": "Enter correct resource and project IDs."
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
