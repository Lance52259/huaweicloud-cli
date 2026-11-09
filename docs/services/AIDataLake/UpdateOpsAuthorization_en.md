# UpdateOpsAuthorization

Enable or disable endpoint ops personnel access authorization. This API is synchronous, with no companion API. When enabled, service ops personnel can access user job logs through the endpoint's configured storage agency within the set time range for problem localization.


- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `PUT /v2/workspaces/{{workspace_id}}/endpoints/{{endpoint_id}}/ops-authorization`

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
  --enabled
    required    boolean    body    **Parameter Description**: Whether to enable ops personnel access authorization.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Enabled.
      - false: Disabled.
    **Default Value**: false。
  --expire_time
    optional    integer    body    **Parameter Description**: Authorization deadline.
    **Constraints**: enabled=Optional when true; must be greater than current time; maximum not exceeding current time+1 year.
    **Value Range**: Timestamp, in seconds. Default is current time+1 day.
    **Default Value**: Current time + 86400 seconds (1 day).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake UpdateOpsAuthorization --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake UpdateOpsAuthorization --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enabled": true,
    "expire_time": 1723622400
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
hcloud AIDataLake UpdateOpsAuthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  enabled
    boolean    **Parameter Description**: Whether valid authorization.
    **Value Range**: 
      - true: Authorization valid.
      - false: Not authorized or authorization expired.
  expire_time
    integer    **Parameter Description**: Authorization deadline. Only when enabled=returns this field; when enabled=is false, this field is not returned.
    **Value Range**: Timestamp, in seconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enabled": true,
  "expire_time": 1723622400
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
