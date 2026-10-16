# DeleteKey

- Description: This API is used to specify the number of days after which a key will be deleted. It can be 7 to 1,096 days.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/schedule-key-deletion`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    required    string    body    Key ID. It should be 36 bytes and match the regular expression ^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$.
    Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --pending_days
    required    string    body    Number of days after which a CMK is scheduled to be deleted. The value can be from 7 to 1,096 days.
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff
```

## Examples

```bash
hcloud KMS DeleteKey --cli-profile=profileName --project_id=value --key_id=value --pending_days=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    Key ID
  key_state
    string    Key state. It can be:
    - 2: enabled
    - 3: disabled
    - 4: pending deletion
    - 5: pending import
    - 7: frozen
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
  "key_state": "4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
