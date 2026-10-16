# CreateSecretTag

Add a secret tag.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/csms/{{secret_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --secret_id
    required    string    path    Secret ID
  --tag.key
    required    string    body    Name of a tag.
    The tag keys of a secret cannot have duplicate values. A tag key can be used for multiple secrets.
    You can add a maximum of 20 tags to a credential.
    Constraints: The value contains 1 to 128 characters and matches the regular expression "^((?!\\s)(?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)(?<!\\s)$".
  --tag.value
    optional    string    body    Tag value.
    Constraints: The value contains a maximum of 255 characters and matches the regular expression "^([\\p{L}\\p{Z}\\p{N}_.:\\/=+\\-@]*)$".
```

## Examples

```bash
hcloud CSMS CreateSecretTag --cli-profile=profileName --project_id=value --secret_id=value --tag.key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
