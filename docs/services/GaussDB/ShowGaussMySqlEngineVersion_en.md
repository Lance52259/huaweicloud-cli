# ShowGaussMySqlEngineVersion

This API is used to query the version of a specified DB engine.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/datastores/{{database_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --database_name
    required    string    path    DB engine. Value: **gaussdb-mysql** (case-insensitive)
```

## Examples

```bash
hcloud GaussDB ShowGaussMySqlEngineVersion --cli-profile=profileName --project_id=value --database_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  datastores.[N].id
    string    DB version ID. The value is unique.
  datastores.[N].name
    string    DB version. Only the two-number major version is returned.
  datastores.[N].version
    string    Compatible open-source DB version. A three-digit open-source version is returned.
  datastores.[N].kernel_version
    string    DB version. A complete four-number version is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datastores": [
    {
      "id": "87620726-6802-46c0-9028-a8785e1f1921",
      "kernel_version": "2.0.28.18",
      "name": "8.0",
      "version": "8.0.22"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
