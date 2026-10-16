# ShowCorpBasicInfo

Querying Enterprise Registration Details as an Enterprise Administrator.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/corp`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
```

## Examples

```bash
hcloud Meeting ShowCorpBasicInfo --cli-profile=profileName --X-Access-Token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Enterprise ID.
  name
    string    Enterprise name.
  address
    string    Enterprise address.
  adminName
    string    Administrator name.
  account
    string    Administrator account.
  phone
    string    Administrator's mobile number.
  country
    string    Country or region that the administrator's mobile number belongs to.
  email
    string    Administrator's email address.
  enableSMS
    boolean    Whether to send meeting notifications by SMS message.
  enableCloudDisk
    boolean    Whether Clouddrive is enabled.
  enablePstn
    boolean    Whether PSTN is enabled.
  autoUserCreate
    boolean    Whether automatic user registration is enabled.
  corpType
    integer    Enterprise type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account": "2d4c9f6eac7945c5b5aad20a18c1451313",
  "address": "address",
  "adminName": "2d4c9f6eac7945c5b5aad20a18c14513",
  "corpType": 0,
  "country": "chinaPR",
  "email": "email@huawei.com",
  "enableCouldDisk": false,
  "enablePstn": true,
  "enableSMS": true,
  "enableUserCreate": false,
  "id": "41692",
  "name": "2d4c9f6eac7945c5b5aad20a18c14513",
  "phone": "+86123456789"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "USG.000000002",
  "error_msg": "Invalid parameter",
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
