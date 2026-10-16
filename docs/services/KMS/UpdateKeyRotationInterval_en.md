# UpdateKeyRotationInterval

- Description: This API is used to modify CMK rotation.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/update-key-rotation-interval`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    required    string    body    Key ID. It should be 36 bytes and match the regular expression **^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$**.
    Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --rotation_interval
    required    integer    body    Rotation interval. The value is an integer ranging from 30 to 365.
    Set the interval based on how often a CMK is used. If it is frequently used, set a short interval; otherwise, set a long one.
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff
```

## Examples

```bash
hcloud KMS UpdateKeyRotationInterval --cli-profile=profileName --project_id=value --key_id=value --rotation_interval=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
