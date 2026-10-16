# DeleteDdmDatabase

This API is used to delete a specific schema to release all its resources.

- Service: DDM (DDM)
- API Version: v1
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/databases/{{database_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --database_name
    required    string    path    Schema name.
  --instance_id
    required    string    path    DDM instance ID.
  --delete_dn_data
    required    boolean    query    Whether data stored on the associated DB instances is deleted. The value can be:
    - true, indicating that the data stored on the associated data nodes is deleted.
    - false, indicating that the data stored on the associated data nodes is not deleted.
```

## Examples

```bash
hcloud DDM DeleteDdmDatabase --cli-profile=profileName --project_id=value --database_name=value --instance_id=value --delete_dn_data=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "database_name": "abc",
  "job_id": "075fabcf-c4f0-4dc3-a734-65449f5cd277"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.290015",
  "error_msg": "Failed to process the request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
