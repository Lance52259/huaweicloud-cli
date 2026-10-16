# DeleteSharedTag

This API is used to delete a tag of a specified file system. If the key to be deleted does not exist, error 404 will be returned.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/sfs-turbo/{{share_id}}/tags/{{key}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key
    required    string    path    Tag key, which can contain a maximum of 128 characters.
    It cannot be left blank and cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). It can contain only letters, digits, hyphens (-), and underscores (_).
    
    When this API is called to delete a tag, if the tag key contains special characters that cannot be directly resolved by the URL, the key needs to be escaped.
  --share_id
    required    string    path    File system ID
```

## Examples

```bash
hcloud SFSTurbo DeleteSharedTag --cli-profile=profileName --project_id=value --key=value --share_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
