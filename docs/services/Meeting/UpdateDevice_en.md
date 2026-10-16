# UpdateDevice

This API is used by an enterprise administrator to modify a terminal.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/dcs/corp/device/{{sn}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --sn
    required    string    path    Terminal SN. The value can contain only numbers, letters, and underscores (_).
    maxLength：30
    minLength：1
  --country
    optional    string    body    [[Country or region that the mobile number belongs to](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)].
  --deptCode
    optional    string    body    Department ID. The default value is the root department.
    Default value: 1.
    maxLength：32
    minLength：0
  --description
    optional    string    body    Terminal description.
    maxLength：128
    minLength：0
  --email
    optional    string    body    Unified email address format.
    maxLength：255
    minLength：0
  --name
    optional    string    body    Terminal name. You are advised to set this parameter to a specific location.
    maxLength：64
    minLength：0
  --phone
    optional    string    body    Mobile number, which must contain the country code.
    For example, a mobile number in Chinese mainland is +86xxxxxxxxxxx. This parameter is combined with the country parameter.The mobile number can contain only numbers.
    maxLength：32
    minLength：0
    > The mobile number or email address must be specified.
  --prjCodeMode
    optional    integer    body    Projection code generation mode.
    - 0: automatic mode.In this mode, the code complexity is controlled based on the IP address reported in the message. For a private IP address, a simple projection code is generated. For a public IP address, a complex projection code is generated.
    - 1: simple mode.
    - 2: complex mode.
  --status
    optional    integer    body    Terminal status.
    * 0: normal.
    * 1: frozen.
```

## Examples

1. Run `hcloud Meeting UpdateDevice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdateDevice --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "country": "value",
    "deptCode": "value",
    "description": "value",
    "email": "value",
    "name": "value",
    "phone": "value",
    "prjCodeMode": 1,
    "status": 1
  },
  "path": {
    "sn": "value"
  }
}
```

```bash
hcloud Meeting UpdateDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "USG.201050002",
  "error_msg": "The device name already exists.",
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
