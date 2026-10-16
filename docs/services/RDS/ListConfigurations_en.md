# ListConfigurations

This API is used to obtain parameter templates, including all of the default and custom parameter templates.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
```

## Examples

```bash
hcloud RDS ListConfigurations --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": [
    {
      "created": "2019-05-15T11:53:34+0000",
      "datastore_name": "mysql",
      "datastore_version_name": "5.6",
      "description": "configuration_test",
      "id": "887ea0d1bb0843c49e8d8e5a09a95652pr01",
      "name": "configuration_test",
      "updated": "2019-05-15T11:53:34+0000",
      "user_defined": true
    },
    {
      "created": "2019-05-27T03:38:51+0000",
      "datastore_name": "mysql",
      "datastore_version_name": "5.7",
      "description": "Default parameter template for MySQL 5.7",
      "id": "3bc1e9cc0d34404b9225ed7a58fb284epr01",
      "name": "Default-MySQL-5.7",
      "updated": "2019-05-27T03:38:51+0000",
      "user_defined": false
    }
  ]
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
