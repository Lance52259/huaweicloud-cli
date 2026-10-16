# CreateRandom

- Description:
  This API is used to generate a random number that is 8 bits to 8,192 bits long.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/gen-random`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --random_data_length
    required    string    body    Bit length of a random number
    The value is a multiple of 8, in the range 8 to 8192.
    Number of bits of a random number. The value is **512**.
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff
```

## Examples

```bash
hcloud KMS CreateRandom --cli-profile=profileName --project_id=value --random_data_length=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  random_data
    string    Random number in hexadecimal format. Two characters represent 1 byte. Its length should be the same as
     **random_data_length**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "random_data": "5791C223E87120BE4B98D168F47A58BB2A88834EEADC"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
