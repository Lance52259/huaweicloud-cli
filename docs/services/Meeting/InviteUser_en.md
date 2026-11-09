# InviteUser

This API is used to invite a user to join an enterprise using the mobile number or email address.
* If the invited user does not exist in the Huawei Cloud Meeting system:
  - The user needs to register with Huawei Cloud Meeting to join the enterprise that uses the free or standard edition.
  - The user is directly added to the enterprise that uses the premium edition. The user receives the initial password of the Huawei Cloud Meeting account and needs to change the password when logging in to Huawei Cloud Meeting using the mobile number or email address.
* If the invited user exists in the Huawei Cloud Meeting system, the user will receive an SMS message or email for confirmation. After accepting the invitation, the user is added to the enterprise. The password of the user account remains unchanged.


- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/dcs/corp/member/add`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --contact
    required    string    body    The background automatically identifies whether the mobile number or email address is used. If the mobile number is used, the mobile number must match the country/region code.
    > Enterprises at the Chinese mainland site can invite users by specifying email addresses or mobile numbers of the users. Only mobile numbers starting with +86 are supported.Enterprises at the International site can invite users only by specifying email addresses of the users.
  --name
    required    string    body    Name of the user.
  --country
    optional    string    body    [[Country or region that the mobile number belongs to](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)].
  --deptCode
    optional    string    body    Department ID. If this parameter is not carried, the root department is used by default.
  --desc
    optional    string    body    Remarks.
  --sortLevel
    optional    integer    body    Sequence number in the corporate directory. A smaller value indicates a higher position in the corporate directory.
  --title
    optional    string    body    Job title.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting InviteUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting InviteUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "contact": "string",
    "country": "string",
    "deptCode": "string",
    "desc": "string",
    "name": "string",
    "sortLevel": 0,
    "title": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting InviteUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  userExist
    boolean    Indicates whether the user exists.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "userExist": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
