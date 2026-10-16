# UpdateMyInfo

This API is used by an enterprise user to modify personal details.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/dcs/member`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --name
    required    string    body    Name.
    maxLength：64
    minLength：1
  --desc
    optional    string    body    Remarks.
    maxLength：128
    minLength：0
  --englishName
    optional    string    body    English name.
    maxLength：64
    minLength：0
  --signature
    optional    string    body    Signature.
    maxLength：512
    minLength：0
  --title
    optional    string    body    Job title.
    maxLength：32
    minLength：0
```

## Examples

1. Run `hcloud Meeting UpdateMyInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdateMyInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "desc": "value",
    "englishName": "value",
    "name": "value",
    "signature": "value",
    "title": "value"
  }
}
```

```bash
hcloud Meeting UpdateMyInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "USG.000000002",
  "error_msg": "Server internal error",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "USG.000000004",
  "error_msg": "Illegal request",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
