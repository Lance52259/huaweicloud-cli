# LoginBuiltInAccount

built in account login

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/login-built-in-account`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    request language. en-us:english. zh-cn:chinese
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    body    datastore type. only mysql supported
```

## Examples

```bash
hcloud DAS LoginBuiltInAccount --cli-profile=profileName --project_id=value --instance_id=value --datastore_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  db_user_id
    string    db user id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "db_user_id": "19a4c22a-8971-408c-9ca4-c5506aec4811"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
