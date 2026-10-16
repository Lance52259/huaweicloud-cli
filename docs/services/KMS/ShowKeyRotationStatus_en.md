# ShowKeyRotationStatus

- Description: This API is used to query CMK rotation.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/get-key-rotation-status`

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
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff
```

## Examples

```bash
hcloud KMS ShowKeyRotationStatus --cli-profile=profileName --project_id=value --key_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_rotation_enabled
    boolean    Key rotation status. The default value is **false**, indicating that key rotation is disabled.
  rotation_interval
    integer    Rotation interval. The value is an integer ranging from 30 to 365.
    Set the interval based on how often a CMK is used. If it is frequently used, set a short interval; otherwise, set a long one.
  last_rotation_time
    string    Last key rotation time. The timestamp indicates the total seconds past the start of the epoch date (January 1, 1970).
  number_of_rotations
    integer    Number of key rotations.
  key_materials.[N].material_id
    string    **Definition**
    Key material ID
    **Range**
    The value is in UUID format.
  key_materials.[N].charge_id
    string    **Definition**
    Billing ID
    **Range**
    N/A
  key_materials.[N].create_time
    string    **Definition**
    Key material creation time
    **Range**
    N/A
  key_materials.[N].expiration_time
    string    **Definition**
    Key material expiration time
    **Range**
    N/A
  key_materials.[N].state
    integer    **Definition**
    Key material status
    **Range**
    The value can be **0** (pending rotation) or **2** (enabled).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "key_rotation_enabled": true,
  "last_rotation_time": "1501578672000",
  "number_of_rotations": 3,
  "rotation_interval": 30
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
