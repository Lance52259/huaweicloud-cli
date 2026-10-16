# ShowCorpAdmin

This API is used to query an enterprise administrator.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/corp/admin/{{account}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --account
    required    string    path    User account.
    * If the account and password authentication mode is used, the value is a Huawei Cloud Meeting account.
    * If the app ID authentication mode is used, the value is a third-party user ID.
  --accountType
    optional    integer    query    Account type.
    * 0: Huawei Cloud Meeting account, which is used for account and password authentication.
    * 1: third-party user ID, which is used for app ID authentication.
    Default value: 0.
```

## Examples

```bash
hcloud Meeting ShowCorpAdmin --cli-profile=profileName --X-Access-Token=value --account=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    User ID.
  account
    string    Administrator account.
  name
    string    Administrator name.
  adminType
    integer    Administrator type.
    0: default administrator.
    1: common administrator.
  email
    string    Email address.
  phone
    string    Mobile number.
  country
    string    [[Country or region that the mobile number belongs to](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)].
  dept.deptCode
    string    Department code.
  dept.corpId
    string    Enterprise ID.
  dept.deptName
    string    Department name.
  dept.deptNamePath
    string    Department name path.
  dept.parentDeptCode
    string    Parent department code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account": "718b8be14f09432caf66f3076505207b",
  "adminType": 1,
  "country": "chinaPR",
  "dept": {
    "corpId": "21808",
    "deptCode": "1",
    "deptName": "d26f1259c4bb4729bf959b296f8e0f9f",
    "deptNamePath": "d26f1259c4bb4729bf959b296f8e0f9f",
    "parentDeptCode": null
  },
  "email": "email@huawei.com",
  "id": "bbde2c9ba2f74176837619db2d0bbb0d",
  "name": "MVsSHnGxEX277tfWgdOj8JDltJe1Lfi1",
  "phone": "+86123456789"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "USG.201040008",
  "error_msg": "Account is not an administrator.",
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
