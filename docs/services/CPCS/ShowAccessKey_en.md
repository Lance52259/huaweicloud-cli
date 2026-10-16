# ShowAccessKey

This API is used to download an AK, which can be downloaded only once.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/apps/{{app_id}}/access-keys/{{access_key_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --access_key_id
    required    string    path    AK ID.
  --app_id
    required    string    path    Application ID.
```

## Examples

```bash
hcloud CPCS ShowAccessKey --cli-profile=profileName --project_id=value --access_key_id=value --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  access_key
    string    Access key of the AK.
  secret_key
    string    Secret key of the AK.
  app_id
    string    Application ID.
  key_name
    string    Key name.
  is_imported
    boolean    Whether to import.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_key": "string",
  "app_id": "string",
  "is_imported": false,
  "key_name": "string",
  "secret_key": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
