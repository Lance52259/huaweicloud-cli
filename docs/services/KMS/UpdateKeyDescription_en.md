# UpdateKeyDescription

- Description: This API is used to modify the description of a CMK.
- Note:
   - The aliases of default master keys (aliases ended with **/default**) cannot be modified.
   - Key description cannot be modified if the key is in **Pending deletion** state.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/update-key-description`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_description
    required    string    body    Key description. It can contain 0 to 255 characters.
  --key_id
    required    string    body    Key ID. It should be 36 bytes and match the regular expression ^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$.
    Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: **919c82d4-8046-4722-9094-35c3c6524cff**
```

## Examples

```bash
hcloud KMS UpdateKeyDescription --cli-profile=profileName --project_id=value --key_description=value --key_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_info.key_id
    string    Key ID.
  key_info.key_description
    string    Key description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "key_info": {
    "key_description": "test",
    "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
