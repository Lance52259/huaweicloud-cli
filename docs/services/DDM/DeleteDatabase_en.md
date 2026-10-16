# DeleteDatabase

This API is used to delete a specific schema to release all its resources.

- Service: DDM (DDM)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/instances/{{instance_id}}/databases/{{ddm_dbname}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ddm_dbname
    required    string    path    Name of the schema to be queried. The name is case-insensitive.
  --instance_id
    required    string    path    DDM instance ID.
  --delete_rds_data
    optional    string    query    Whether data stored on the associated DB instances is deleted. The value can be:
    - true, indicating that the data stored on the associated data nodes is deleted.
    - false, indicating that the data stored on the associated data nodes is not deleted.
    This parameter is left empty by default.
```

## Examples

```bash
hcloud DDM DeleteDatabase --cli-profile=profileName --project_id=value --ddm_dbname=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
