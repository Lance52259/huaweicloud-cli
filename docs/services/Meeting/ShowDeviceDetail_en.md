# ShowDeviceDetail

This API is used by an enterprise administrator to query terminal details.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/corp/device/{{sn}}`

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
```

## Examples

```bash
hcloud Meeting ShowDeviceDetail --cli-profile=profileName --X-Access-Token=value --sn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Device name.
  type
    string    Terminal type, which is used to distinguish Huawei-developed or third-party terminals.
  model
    string    Device model. The value is an enumerated type. Currently, only TE series hard terminals are supported. You can obtain the terminal models using the API in [[Obtaining All Terminal Models](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)].
  sn
    string    Terminal SN. The value can contain only numbers, letters, and underscores (_).
  account
    string    Built-in account of the hard terminal.
  number
    string    SIP number bound to the terminal.
  prjCodeMode
    integer    Projection code generation mode.
    * 0: automatic mode.In this mode, the code complexity is controlled based on the IP address reported in the message. For a private IP address, a simple projection code is generated. For a public IP address, a complex projection code is generated.
    * 1: simple mode.
    * 2: complex mode.
  deptCode
    string    Department code.
  deptName
    string    Department name.
  deptNamePath
    string    Department name path.
  phone
    string    Mobile number.
  country
    string    [[Country or region that the mobile number belongs to](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)].
  email
    string    Email address.
  description
    string    Terminal description.
  status
    integer    Terminal status.
    * 0: normal.
    * 1: frozen.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account": "5c10fb8f62874c00bcfea9a96a6f9f9a",
  "country": "chinaPR",
  "deptCode": "1",
  "deptName": "root department",
  "deptNamePath": "root department",
  "description": "description",
  "email": "email@huawei.com",
  "model": "TE10",
  "name": "8fe890aadb654543a13dc78dfcf6e186",
  "number": "+8657106885",
  "phone": "+86123456789",
  "prjCodeMode": 0,
  "sn": "eT6KJz2B80iBkSeAbSQLUxltHNF6e7",
  "status": 0,
  "type": "TE"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "USG.201050000",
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
