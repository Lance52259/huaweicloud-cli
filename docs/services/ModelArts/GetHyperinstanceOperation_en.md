# GetHyperinstanceOperation

This API is used to query details about a specified operation. This interface is applicable to the following scenarios: Users can use this interface to obtain information about the execution and status of an operation for troubleshooting or operation audit. The prerequisites for using this API are that you have logged in to the system and have the permission to query operation details, and the specified operation exists. After the query operation is complete, the interface returns the detailed information about the specified operation, including the operation ID, operation type, execution status, start time, end time, and operation result. If the user does not have the operation permission, the specified operation does not exist, or the operation ID is invalid, the interface returns the corresponding error information.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/hyperinstance/{{id}}/operation/{{operation_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Parameter Description**: Lite Server super node instance ID.
    **Constraints**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$.
    **Value Range**: N/A.
    **Default Value**:N/A.
  --operation_id
    required    string    path    **Parameter Description**: Operation ID.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**:N/A.
```

## Examples

```bash
hcloud ModelArts GetHyperinstanceOperation --cli-profile=profileName --project_id=value --id=value --operation_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  operation_id
    string    **Definition**: Operation ID.
    **Range**: 8 to 36 characters
  operation_status
    string    **Definition**: Operation status.
    **Range**: 8 to 36 characters
  operation_type
    string    **Definition**: Operation type.
    **Range**: 8 to 36 characters
  operation_error.code
    string    **Definition**: Error code.
    **Range**: 8 to 36 characters
  operation_error.message
    string    **Definition**: Error message.
    **Range**: 2 to 512 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operation_id": "UUID",
  "operation_status": "running"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
