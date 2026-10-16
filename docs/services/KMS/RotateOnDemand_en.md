# RotateOnDemand

This API is used to import key materials for external keys. You need to import the key materials before performing rotation.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/rotate-on-demand`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    required    string    body    **Definition**
    Key ID
    **Constraints**
    - The value must be a 36-byte ID.
    - The value must match the regular expression **^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$**.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud KMS RotateOnDemand --cli-profile=profileName --project_id=value --key_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    **Definition**
    Key ID
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "key_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
