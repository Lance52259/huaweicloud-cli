# GetDevServerOperation

This API is used to obtain the details of a specified operation. It is used when you need to know the execution status of an operation for troubleshooting or operation audit. Before using this API, ensure that you have logged in to the system and have the permission to query the details of an operation, and the specified operation exists. After the query, the API returns the details of the specified operation, including the operation ID, operation type, execution status, start time, end time, and operation result. If you do not have the operation permission, the specified operation does not exist, or the operation ID is invalid, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/{{id}}/operation/{{operation_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Lite Server instance ID.
    **Constraints**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
    **Range**: N/A
    **Default Value**: N/A
  --operation_id
    required    string    path    **Definition**: Operation ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts GetDevServerOperation --cli-profile=profileName --project_id=value --id=value --operation_id=value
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
  "operation_status": "running",
  "operation_type": "node_detach_volume"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
