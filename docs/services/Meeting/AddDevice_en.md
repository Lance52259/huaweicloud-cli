# AddDevice

This API is used by an enterprise administrator to add a hard terminal. Hard terminals include DP300, HUAWEI Bar series, HUAWEI Board, and TE series.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/dcs/corp/device`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --model
    required    string    body    Device model. The value is an enumerated type. Currently, only TE series and some third-party hard terminals are supported. You can obtain the terminal models using the API in [[Obtaining All Terminal Models](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0092.html)].
    maxLength：128
    minLength：1
  --name
    required    string    body    Terminal name, which can be customized. You are advised to set this parameter to a specific location for easy identification.
    maxLength：64
    minLength：1
  --country
    optional    string    body    [[Country or region that the mobile number belongs to](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)].
    Default value: chinaPR.
  --deptCode
    optional    string    body    Department ID. The default value is the root department.
    Default value: 1.
    maxLength：32
    minLength：1
  --description
    optional    string    body    Terminal description.
    maxLength：128
    minLength：0
  --email
    optional    string    body    Unified email address format.
    maxLength：255
    minLength：0
  --phone
    optional    string    body    Mobile number, which must contain the country code. For example, a mobile number in Chinese mainland is +86xxxxxxxxxxx. This parameter is combined with the country parameter.The mobile number can contain only numbers.
    maxLength：32
    minLength：0
    > The mobile number or email address must be specified.
  --prjCodeMode
    optional    integer    body    Projection code generation mode.
    * 0: automatic mode.In this mode, the code complexity is controlled based on the IP address reported in the message. For a private IP address, a simple projection code is generated. For a public IP address, a complex projection code is generated.
    * 1: simple mode.
    * 2: complex mode.
    Default value: 0.
  --sendNotify
    optional    string    body    Whether to send email and SMS notifications.
    * 0: no.
    * If this parameter is null or set to other values, email and SMS notifications are sent.
  --sn
    optional    string    body    Terminal SN. The value can contain only numbers, letters, and underscores (_).
    maxLength：30
    minLength：1
  --status
    optional    integer    body    Terminal status.
    * 0: normal.
    * 1: frozen.
    Default value: 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting AddDevice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting AddDevice --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "country": "chinaPR",
    "deptCode": "1",
    "description": "description",
    "email": "email@huawei.com",
    "model": "TE30",
    "name": "Hangzhou Meeting Room Z5-203",
    "phone": "+86123456789",
    "prjCodeMode": 0,
    "sendNotify": "0",
    "sn": "I2lwxg01VgZWM1bmzEBzpC52ZvvOw3",
    "status": 0
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting AddDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "account": "3d721661fac040daaeb6e93a5fbbea3f",
  "country": "chinaPR",
  "deptCode": "1",
  "deptName": "root department",
  "deptNamePath": "root department",
  "description": "description",
  "email": "email@huawei.com",
  "model": "TE30",
  "name": "c501763799ba442ca041c53e4cf3aa57",
  "number": "+8657155498",
  "phone": "+86123456789",
  "prjCodeMode": 0,
  "sn": "I2lwxg01VgZWM1bmzEBzpC52ZvvOw3",
  "status": 0,
  "type": "TE"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "USG.201050005",
  "error_msg": "The number of terminals exceeds the upper limit. Check the purchased hard terminal resources.",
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
