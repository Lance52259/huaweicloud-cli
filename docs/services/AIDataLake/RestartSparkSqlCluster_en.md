# RestartSparkSqlCluster

Restart SparkSql Cluster. This API is asynchronous. After a successful call, it returns the operation ID (operation_ID). You can query through Show Spark Operator State API to query operation execution results, see[Show Spark Operator State] (ShowSparkOperatorState.xml).

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/endpoints/{{endpoint_name}}/spark-sqls/restart-cluster`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --endpoint_name
    required    string    path    **Parameter Description**: Endpoint name, used to identify the access point of the SparkSql cluster.
    **Constraints**: N/A.
    **Value Range**: Can only consist of lowercase letters, numbers and hyphens, must start with a lowercase letter and end with a lowercase letter or number, with length is 1-63 characters.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --restart_strategy
    required    string    body    **Parameter Description**: Cluster restart policy, used to specify the restart method.
    **Constraints**: N/A.
    **Value Range**:
    - FORCE: Force restart, does not wait for running jobs to complete.
    - GRACEFUL: Graceful restart, waits for all running jobs to complete before restarting.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake RestartSparkSqlCluster --cli-profile=profileName --endpoint_name=value --workspace_id=value --restart_strategy=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operation_id": "019ed01e-b10e-71da-bd83-523d97796ec2"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter restart_strategy",
  "solution_msg": "Please check the input parameters according to the documentation(restart_strategy for restart cluster)."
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
