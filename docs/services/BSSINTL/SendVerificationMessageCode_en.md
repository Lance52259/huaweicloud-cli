# SendVerificationMessageCode

When an email address is used for registration, this API is used to send a verification code to the email address to verify the registration information.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/bases/verificationcode/send`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL SendVerificationMessageCode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL SendVerificationMessageCode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "email": "email@website.com",
    "lang": "en-us",
    "receiver_type": 1,
    "timeout": 5
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL SendVerificationMessageCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
