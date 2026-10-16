# ShowSparkOperatorState

Query Spark asynchronous operation execution status, used to get the current status and execution results of asynchronous operations (such as cluster restart). This API is synchronous.


- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/spark-operators/{{operation_id}}/show-state`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --operation_id
    required    string    path    **Parameter Description**: Asynchronous operation unique ID, used to identify an asynchronous operation (such as cluster restart).
    **Constraints**: N/A.
    **Value Range**: Can only consist of English letters, numbers and hyphens, length is 1-64 characters.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake ShowSparkOperatorState --cli-profile=profileName --operation_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1781494373844,
  "end_time": 1781494381804,
  "message": "Operation completed successfully",
  "operator_info": {
    "endpoint_name": "spark-sql-cwk",
    "restart_strategy": "FORCE",
    "type": "RESTART_CLUSTER"
  },
  "status": "SUCCESS"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter operation_id",
  "solution_msg": "Please check the input parameters according to the documentation(operation_id for show operator state)."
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
