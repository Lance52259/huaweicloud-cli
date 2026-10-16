# UpdateKeyAlias

- Description: This command is used to modify the alias of a CMK.
- Note:
   - The aliases of Default master keys (aliases ended with **/default**) cannot be modified.
   - A key alias cannot be changed if the key is in **Pending deletion** state.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/update-key-alias`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_alias
    required    string    body    Alias of a non-default CMK. The value can contain 1 to 255 characters and must match the regular expression **^[a-zA-Z0-9:/_-]{1,255}$**.
    The suffix cannot be **/default**.
  --key_id
    required    string    body    Key ID. It should be 36 bytes and match the regular expression ^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$.
    Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: **919c82d4-8046-4722-9094-35c3c6524cff**
```

## Examples

```bash
hcloud KMS UpdateKeyAlias --cli-profile=profileName --project_id=value --key_alias=value --key_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_info.key_id
    string    Key ID.
  key_info.key_alias
    string    Key alias.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "key_info": {
    "key_alias": "test",
    "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
