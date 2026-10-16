# SendVerificationMessageCode

When an email address is used for registration, this API is used to send a verification code to the email address to verify the registration information.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/bases/verificationcode/send`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --email
    required    string    body    Email that receives the verification code.
  --receiver_type
    required    integer    body    Verification code type. 2: Send an email verification code.
  --lang
    optional    string    body    Language in which the email verification code is sent. zh-cn: Chinese.en-us: English
  --timeout
    optional    integer    body    Timeout of sending a verification code. If this parameter is not included in the request parameters or is set to null, the default timeout interval 5 minutes is used. If the value of this parameter is greater than 60, the value is fixed to 5 minutes. Unit: minutes
```

## Examples

1. Run `hcloud BSSINTL SendVerificationMessageCode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL SendVerificationMessageCode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "email": "value",
    "lang": "value",
    "receiver_type": 1,
    "timeout": 1
  }
}
```

```bash
hcloud BSSINTL SendVerificationMessageCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
