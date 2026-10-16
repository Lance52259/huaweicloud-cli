# VerifyMac

This API is used to verify message authentication code.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/verify-mac`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    required    string    body    Key ID
  --mac
    required    string    body    Message Authentication Code to be verified
  --mac_algorithm
    required    string    body    Mac algorithm. **HMAC_SM3** is supported only in China. Possible values are as follows:
    - **HMAC_SHA_256**
    - **HMAC_SHA_384**
    - **HMAC_SHA_512**
    - **HMAC_SM3**
  --message
    required    string    body    Message to be processed. The original message can contain 1 to 4,096 characters. Convert the original message to the Base64 format before importing it.
```

## Examples

1. Run `hcloud KMS VerifyMac --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS VerifyMac --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "key_id": "value",
    "mac": "value",
    "mac_algorithm": "value",
    "message": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS VerifyMac --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    Key ID
  mac_algorithm
    string    Mac algorithm
  mac_valid
    boolean    Verification result
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "key_id": "826314dd-1b5b-4037-b976-5f9b7a17df46",
  "mac_algorithm": "HMAC_SHA_256",
  "mac_valid": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
