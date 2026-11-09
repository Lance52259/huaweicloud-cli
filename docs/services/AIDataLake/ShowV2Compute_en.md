# ShowV2Compute

View detailed information of the specified compute resource. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/computes/{{compute_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --compute_id
    required    string    path    **Parameter Description**: Compute resource ID.
    **Constraints**: N/A.
    **Value Range**: Length is 36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake ShowV2Compute --cli-profile=profileName --compute_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    -
  id
    string    **Parameter Description**: Compute resource ID.
    **Value Range**: Length is 36 characters, combination of English letters, numbers and hyphens.
  name
    string    **Parameter Description**: Compute resource name.
    **Value Range**: Length is 1-63 characters, following RFC 1035 specification, supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number.
  name
    string    **Parameter Description**: Compute resource name.
    **Constraints**: N/A.
    **Value Range**: Length is 1-63 characters, following RFC 1035 specification, supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number.
    **Default Value**: N/A.
  description
    string    **Parameter Description**: Resource description information.
    **Value Range**: Character length is 0-512 characters.
  description
    string    **Parameter Description**: Resource description information.
    **Value Range**: Does not allow exclamation marks, less-than signs, greater-than signs, equals signs, ampersand signs, double quotes, or single quotes. Character length is0~1000characters.
  charge_mode
    string    **Parameter Description**: Billing mode.
    **Value Range**: 
      - postPaid: Pay-per-use billing.
      - prePaid: Subscription billing.
    **Default Value**: N/A.
  charge_mode
    string    **Parameter Description**: Billing mode.
    **Value Range**: 
      - postPaid: Pay-per-use billing.
      - prePaid: Subscription billing.
  capacity.[N].type
    string    **Parameter Description**: Resource type.
    **Value Range**: CPU、GPU、NPU。
  capacity.[N].capacity
    integer    **Parameter Description**: Resource capacity count.
    **Value Range**: 0~48000。
  capacity.[N].spec_code
    string    **Parameter Description**: Specification code.
    **Value Range**: Length is 1-64 characters, combination of English letters, numbers and hyphens.
  capacity.[N].resource_id
    string    **Parameter Description**: Resource ID.
    **Value Range**: Length is 1-64 characters, combination of English letters, numbers and hyphens.
  properties
    string    **Parameter Description**: Other attribute key-value pair mapping.
  properties.{*}
    string    **Parameter Description**: Compute resource extra attribute key-value pair mapping.
  tags.[N].key
    string    **Parameter Description**: Tag key.
    **Constraints**: N/A.
    **Value Range**: Length is 1-128 characters, combination of English letters, numbers, underscores, hyphens, and periods.
    **Default Value**: N/A.
  tags.[N].value
    string    **Parameter Description**: Tag value.
    **Constraints**: N/A.
    **Value Range**: Length is 0-255 characters.
    **Default Value**: N/A.
  prometheus_config
    string    **Parameter Description**: Prometheus monitoring configuration。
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
  update_time
    string    -
  update_time
    string    **Parameter Description**: Resource update time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  create_time
    string    -
  create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  status
    string    **Parameter Description**: Resource status.
    **Value Range**: 
      - PREPARING: Creating.
      - RELEASING: Releasing.
      - RUNNING: Running.
      - SCALEIN: Scaling in.
      - SCALEOUT: Scaling out.
      - FREEZING: Freezing.
      - DELETED: Deleted.
      - DELETING: Deleting.
      - FAILED: Failed.
      - ORDER_PAYING: Order payment in progress.
  status
    string    **Parameter Description**: Resource status.
    **Value Range**: 
      - PREPARING: Creating.
      - RELEASING: Releasing.
      - RUNNING: Running.
      - SCALEIN: Scaling in.
      - SCALEOUT: Scaling out.
      - FREEZING: Freezing.
      - DELETED: Deleted.
      - DELETING: Deleting.
      - FAILED: Failed.
      - ORDER_PAYING: Order payment in progress.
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
  error
    object    **Parameter Description**: Text message content returned on failure, including error code and error description.
  error.error_code
    string    **Parameter Description**: Error code when status is failed.
    **Value Range**: Length is0~36characters.
  error.error_msg
    string    **Parameter Description**: Error when status is failed message.
    **Value Range**: Length is 0-1024 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "capacity": [
    {
      "capacity": 1000,
      "resource_id": "cpu.03141229-84cd-4b1b-9733-dd124320c125",
      "spec_code": "aidatalake.cpu.x86.general.1c4g",
      "type": "CPU"
    }
  ],
  "charge_mode": "postPaid",
  "create_time": "2025-01-10T03:37:12.000+00:00",
  "creator": {
    "domain_id": "domain_id",
    "domain_name": "domain_name",
    "user_id": "user_id",
    "user_name": "user_name"
  },
  "description": "description",
  "error": {},
  "id": "03141229-84cd-4b1b-9733-dd124320c125",
  "name": "compute-01",
  "prometheus_config": {
    "aom_prometheus_id": "prometheus-001",
    "enable": true
  },
  "status": "RUNNING",
  "tags": [
    {
      "key": "test",
      "value": "ai"
    }
  ],
  "update_time": "2025-01-10T03:37:12.000+00:00"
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
