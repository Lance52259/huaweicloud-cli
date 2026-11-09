# UpdateDevice

This API is used by an enterprise administrator to modify a terminal.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/dcs/corp/device/{{sn}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting UpdateDevice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdateDevice --skeleton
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
    "name": "Hangzhou-Z5-Room23",
    "phone": "+86123456789",
    "prjCodeMode": 0,
    "status": 0
  },
  "path": {
    "sn": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting UpdateDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
