# AssociateAlias

Associate an alias.
You can associate the alias of a key to another key.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/alias/associate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alias
    required    string    body    Alias to be associated
  --target_key_id
    required    string    body    Key ID to be associated
```

## Examples

```bash
hcloud KMS AssociateAlias --cli-profile=profileName --project_id=value --alias=value --target_key_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  domain_id
    string    Account ID
  key_id
    string    Key ID
  alias
    string    Alias
  alias_urn
    string    Alias resource locater
  create_time
    string    Creation time
  update_time
    string    Update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alias": "kms-1234",
  "alias_urn": "kms:cn-north-7:3bab8e245e854f68af5967c00dd43127:alias:kms-1234",
  "create_time": "2024-04-01T00:00:00Z",
  "domain_id": "3bab8e245e854f68af5967c00dd43127",
  "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
  "update_time": "2024-04-01T00:00:00Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
