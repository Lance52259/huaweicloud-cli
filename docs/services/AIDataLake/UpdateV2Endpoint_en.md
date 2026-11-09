# UpdateV2Endpoint

Update Endpoint. Users can update through this API Endpoint's name, description, engine configuration, capacity, monitoring configuration, etc. This API is asynchronous. Can be obtained through Show Endpoint API to get operation results, see Show Endpoint。

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `PUT /v2/workspaces/{{workspace_id}}/endpoints/{{endpoint_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --endpoint_id
    required    string    path    **Parameter Description**: Endpoint ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --capacity.[N].maximum_capacity
    optional    integer    body    **Parameter Description**: Resource count.
    **Constraints**: N/A.
    **Value Range**: 1~10000。
    **Default Value**: N/A.
  --capacity.[N].minimum_capacity
    optional    integer    body    **Parameter Description**: Minimum resource count.
    **Constraints**: N/A.
    **Value Range**: 0-10000, less than or equal to maximum_capacity。
    **Default Value**: N/A.
  --capacity.[N].spec_code
    optional    string    body    **Parameter Description**: Resource specification.
    **Constraints**: Update Endpoint, this parameter cannot be changed, required for reserved resource and hybrid mode endpoints.
    **Value Range**: Length is 1-64 characters.
    **Default Value**: N/A.
  --capacity.[N].type
    optional    string    body    **Parameter Description**: Resource type.
    **Constraints**: N/A.
    **Value Range**: 
      - CPU: CPU resource.
      - GPU: GPU resource.
      - NPU: NPU resource.
    **Default Value**: N/A.
  --capacity.[N].use_ondemand_resource
    optional    boolean    body    **Parameter Description**: Whether capacity uses elastic resources.
    **Constraints**: Update Endpoint, this parameter cannot be changed.
    **Value Range**: 
      - true: Uses elastic resources.
      - false: Does not use elastic resources.
    **Default Value**: false。
  --credential
    optional    string    body    **Parameter Description**: Endpoint-level user agency name, used for endpoint storage configuration permission authentication, and as the default agency when running jobs.
    **Constraints**: When the endpoint type is spark_sql、spark_job、flink_this field is required when job.
  --credential.agency_name
    optional    string    body    **Parameter Description**: Endpoint-level user agency name, used for endpoint storage configuration permission authentication, and as the default agency when running jobs.
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters.
    **Default Value**: N/A.
  --description
    optional    string    body    **Parameter Description**: Resource description information.
    **Constraints**: N/A.
    **Value Range**: Length is 0-1000 characters, supports Chinese characters, English letters, numbers and special characters.
    **Default Value**: N/A.
  --description
    optional    string    body    **Parameter Description**: Resource description information.
    **Value Range**: Does not allow exclamation marks, less-than signs, greater-than signs, equals signs, ampersand signs, double quotes, or single quotes. Character length is0~1000characters.
  --display_name
    optional    string    body    **Parameter Description**: Endpoint display name.
    **Constraints**: N/A.
    **Value Range**: Length is 1-63 characters, supports lowercase letters, numbers, hyphens, and Chinese characters.
    **Default Value**: N/A.
  --display_name
    optional    string    body    **Parameter Description**: Endpoint display name.
    **Value Range**: Length is 1-63 characters, supports letters, numbers, hyphens, and Chinese characters.
  --engine
    optional    string    body    **Parameter Description**: Update engine configuration.
    **Constraints**: type values: TESTSparkJob, SparkSql, RayJob, RayCluster, FlinkJob, AuraJob, AuraJobV2, RayService.
  --engine.image
    optional    string    body    **Parameter Description**: Image configuration.
  --engine.image.id
    optional    string    body    **Parameter Description**: Image ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --engine.image.version_id
    optional    string    body    **Parameter Description**: Image version ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --engine.scheduling_config
    optional    string    body    **Parameter Description**: SparkJob scheduling configuration.
  --engine.scheduling_config.fifo_tolerance_seconds
    optional    integer    body    **Parameter Description**: FIFO allowed concurrent time (seconds).
    **Constraints**: N/A.
    **Value Range**: 0~3600。
  --engine.scheduling_config.max_concurrent_jobs
    optional    integer    body    **Parameter Description**: Maximum concurrent job count for the endpoint.
    **Constraints**: N/A.
    **Value Range**: 1~1000。
  --engine.scheduling_config.scheduling_policy
    optional    string    body    **Parameter Description**: Job scheduling policy, supports random and FIFO.
    **Constraints**: N/A.
    **Value Range**: 
    - RANDOM: Random.
    - FIFO: First in, first out.
  --engine.spark_config.{*}
    optional    string    body    **Parameter Description**: Spark parameter configuration.
    **Constraints**: Maximum count is 100.
  --engine.type
    optional    string    body    **Parameter Description**: Engine Type.
    **Constraints and Limitations**: N/A.
    **Value Range**：SparkJob。
    **Default value**: N/A.
  --lts_config
    optional    string    body    **Parameter Description**: LTS (Cloud Log Service) configuration.
  --lts_config.enable
    optional    boolean    body    **Parameter Description**: Whether to enable LTS logs.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Enabled.
      - false: Not enabled.
    **Default Value**: false。
  --lts_config.lts_group_id
    optional    string    body    **Parameter Description**: LTS log group ID.
    **Constraints**: Needs to be configured when enable is true.
    **Value Range**: Length is 1-36 characters, supports English letters, numbers and hyphens.
    **Default Value**: N/A.
  --lts_config.lts_stream_id
    optional    string    body    **Parameter Description**: LTS log stream ID.
    **Constraints**: Needs to be configured when enable is true.
    **Value Range**: Length is 1-36 characters, supports English letters, numbers and hyphens.
    **Default Value**: N/A.
  --prometheus_config
    optional    string    body    **Parameter Description**: AOM access configuration.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --prometheus_config.aom_prometheus_id
    optional    string    body    **Parameter Description**: AOM Prometheus instance ID.
    **Constraints**: N/A.
    **Value Range**: Length is 0-256 characters, supports English letters, numbers, hyphens and underscores.
    **Default Value**: N/A.
  --prometheus_config.enable
    optional    boolean    body    **Parameter Description**: Whether to connect to AOM.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Connect to AOM.
      - false: Do not connect to AOM.
    **Default Value**: false。
  --tags.[N].key
    optional    string    body    **Parameter Description**: Resource tag key.
    **Constraints**: N/A.
    **Value Range**: Length 1-128 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  --tags.[N].value
    optional    string    body    **Parameter Description**: Resource tag value.
    **Constraints**: N/A.
    **Value Range**: Length 0-255 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake UpdateV2Endpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake UpdateV2Endpoint --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "capacity": [
      {
        "maximum_capacity": 1000,
        "minimum_capacity": 0,
        "spec_code": "xxx",
        "type": "CPU",
        "use_ondemand_resource": true
      }
    ],
    "credential": {
      "agency_name": ""
    },
    "description": {},
    "display_name": {},
    "engine": {
      "image": {
        "id": "string",
        "version_id": "string"
      },
      "scheduling_config": {
        "fifo_tolerance_seconds": 0,
        "max_concurrent_jobs": 0,
        "scheduling_policy": "RANDOM"
      },
      "spark_config": {
        "{*}": "value"
      },
      "type": "SparkJob"
    },
    "lts_config": {
      "enable": true,
      "lts_group_id": "log-group-001",
      "lts_stream_id": "log-stream-001"
    },
    "prometheus_config": {
      "aom_prometheus_id": "prometheus-001",
      "enable": false
    },
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ]
  },
  "path": {
    "endpoint_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake UpdateV2Endpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Parameter Description**: Endpoint ID.
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens.
  id
    string    **Parameter Description**: Endpoint ID.
    **Value Range**: Length is 1-64 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  name
    string    **Parameter Description**: Endpoint name.
    **Value Range**: Length is 1-63 characters, following RFC 1035 specification, supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number.
  name
    string    **Parameter Description**: Endpoint name.
    **Value Range**: Length is 1-63 characters, following RFC 1035 specification, supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number.
  display_name
    string    **Parameter Description**: Endpoint display name.
    **Value Range**: Length is 1-63 characters, supports lowercase letters, numbers, hyphens, and Chinese characters.
  display_name
    string    **Parameter Description**: Endpoint display name.
    **Value Range**: Length is 1-63 characters, supports letters, numbers, hyphens, and Chinese characters.
  description
    string    **Parameter Description**: Resource description information.
    **Value Range**: Length is 0-1000 characters, supports Chinese characters, English letters, numbers and special characters.
  description
    string    **Parameter Description**: Resource description information.
    **Value Range**: Does not allow exclamation marks, less-than signs, greater-than signs, equals signs, ampersand signs, double quotes, or single quotes. Character length is0~1000characters.
  status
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
  status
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
  engine
    object    **Parameter Description**: Engine configuration.
  capacity
    string    **Parameter Description**: Compute resource capacity configuration.
  capacity.[N].type
    string    **Parameter Description**: Resource type.
    **Constraints**: N/A.
    **Value Range**: 
      - CPU: CPU resource.
      - GPU: GPU resource.
      - NPU: NPU resource.
    **Default Value**: N/A.
  capacity.[N].maximum_capacity
    integer    **Parameter Description**: Resource count.
    **Constraints**: N/A.
    **Value Range**: 1~10000。
    **Default Value**: N/A.
  capacity.[N].minimum_capacity
    integer    **Parameter Description**: Minimum resource count.
    **Constraints**: N/A.
    **Value Range**: 0-10000, less than or equal to maximum_capacity。
    **Default Value**: N/A.
  capacity.[N].spec_code
    string    **Parameter Description**: Resource specification.
    **Constraints**: Update Endpoint, this parameter cannot be changed, required for reserved resource and hybrid mode endpoints.
    **Value Range**: Length is 1-64 characters.
    **Default Value**: N/A.
  capacity.[N].use_ondemand_resource
    boolean    **Parameter Description**: Whether capacity uses elastic resources.
    **Constraints**: Update Endpoint, this parameter cannot be changed.
    **Value Range**: 
      - true: Uses elastic resources.
      - false: Does not use elastic resources.
    **Default Value**: false。
  resource_type
    string    **Parameter Description**: Resource usage mode.
    **Value Range**: 
      - RESERVED: Reserved resources.
      - ONDEMAND: On-demand elastic.
      - HYBRID: Hybrid mode.
  resource_type
    string    **Parameter Description**: Resource usage mode.
    **Constraints**: N/A.
    **Value Range**: 
      - RESERVED: Reserved resources.
      - ONDEMAND: On-demand elastic.
      - HYBRID: Hybrid mode.
    **Default Value**: N/A.
  create_time
    string    -
  create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  update_time
    string    -
  update_time
    string    **Parameter Description**: Resource update time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  compute_id
    string    -
  compute_id
    string    **Parameter Description**: Compute resource ID.
    **Value Range**: Length is 36 characters, combination of English letters, numbers and hyphens.
  credential
    string    **Parameter Description**: Endpoint-level user agency name, used for endpoint storage configuration permission authentication, and as the default agency when running jobs.
  credential.agency_name
    string    **Parameter Description**: Endpoint-level user agency name, used for endpoint storage configuration permission authentication, and as the default agency when running jobs.
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters.
    **Default Value**: N/A.
  creator
    string    **Parameter Description**: Resource owner information.
  creator.domain_name
    string    **Parameter Description**: Tenant name.
    **Value Range**: Length is 1-64 characters.
  creator.domain_id
    string    **Parameter Description**: Tenant ID.
    **Value Range**: Length is 1-64 characters.
  creator.user_name
    string    **Parameter Description**: User name.
    **Value Range**: Length is 1-64 characters.
  creator.user_id
    string    **Parameter Description**: User ID.
    **Value Range**: Length is 1-64 characters.
  tags.[N].key
    string    **Parameter Description**: Resource tag key.
    **Constraints**: N/A.
    **Value Range**: Length 1-128 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  tags.[N].value
    string    **Parameter Description**: Resource tag value.
    **Constraints**: N/A.
    **Value Range**: Length 0-255 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  error
    string    **Parameter Description**: Text message content returned on failure, including error code and error description.
  error.error_code
    string    **Parameter Description**: Error code when status is failed.
    **Value Range**: Length is0~36characters.
  error.error_msg
    string    **Parameter Description**: Error when status is failed message.
    **Value Range**: Length is 0-1024 characters.
  prometheus_config
    string    **Parameter Description**: AOM access configuration.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  prometheus_config.enable
    boolean    **Parameter Description**: Whether to connect to AOM.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Connect to AOM.
      - false: Do not connect to AOM.
    **Default Value**: false。
  prometheus_config.aom_prometheus_id
    string    **Parameter Description**: AOM Prometheus instance ID.
    **Constraints**: N/A.
    **Value Range**: Length is 0-256 characters, supports English letters, numbers, hyphens and underscores.
    **Default Value**: N/A.
  lts_config
    string    **Parameter Description**: LTS (Cloud Log Service) configuration.
  lts_config.enable
    boolean    **Parameter Description**: Whether to enable LTS logs.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Enabled.
      - false: Not enabled.
    **Default Value**: false。
  lts_config.lts_group_id
    string    **Parameter Description**: LTS log group ID.
    **Constraints**: Needs to be configured when enable is true.
    **Value Range**: Length is 1-36 characters, supports English letters, numbers and hyphens.
    **Default Value**: N/A.
  lts_config.lts_stream_id
    string    **Parameter Description**: LTS log stream ID.
    **Constraints**: Needs to be configured when enable is true.
    **Value Range**: Length is 1-36 characters, supports English letters, numbers and hyphens.
    **Default Value**: N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
  "lts_config": {
    "enable": true,
    "lts_group_id": "log-group-001",
    "lts_stream_id": "log-stream-001"
  },
  "name": {},
  "prometheus_config": {
    "aom_prometheus_id": "prometheus-001",
    "enable": false
  },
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
