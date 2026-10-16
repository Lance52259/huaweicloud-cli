# BatchShowUserDetails

Querying User Details in Batches, querying details of a specified third-party account

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/abs/users/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --idType
    optional    string    query    Query Type. Default USER_ID.
    * USER_ID：Queries user details based on the Huawei Cloud Meeting user ID
    * THIRD_ACCOUNT：Queries user details based on the third-party account.
  --[N].id
    optional    string    body    User ID or third-party account
```

## Examples

```bash
hcloud Meeting BatchShowUserDetails --cli-profile=profileName --X-Access-Token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    string    User ID.
  [N].statusCode
    integer    When user details are queried, the response varies depending on the scenario.
    * 0: If the query is successful and the user information has changed, the new user information is returned in the response.
    * 1: If the query is successful and the user information has not changed, only the user ID is returned in the response.
    * 2: The user does not exist.
    * 3: No permissions to query the user.
  [N].account
    string    User account.
  [N].name
    string    Name of the user.
  [N].englishName
    string    English name of the user.
  [N].email
    string    Email address.
  [N].phone
    string    Mobile number.
  [N].deptName
    string    Department that the user belongs to.
  [N].number
    string    SIP number.
  [N].updateTime
    integer    Time when the user information was last updated.
  [N].isHardTerminal
    boolean    Whether the account is a hard terminal account.
  [N].vmrId
    string    Personal meeting ID.
  [N].signature
    string    User signature.
  [N].title
    string    Job title.
  [N].description
    string    User description.
  [N].hidePhone
    boolean    Whether to hide the user's mobile number. If the value is true, the mobile number of the user is not returned when other users query the user.
  [N].type
    string    User type:
    * NORMAL_USER: common user.
    * HARD_TERMINAL: hard terminal user.
    * WHITE_BOARD: third-party whiteboard.
    * HW_VISION_MEMBER: smart TV.
    * IDEA_HUB_MEMBER: IdeaHub user.
  [N].deptCodes.[N]
    array<string>    Department code list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "account": "Zhangsan@example.com",
    "deptCodes": [
      "1"
    ],
    "deptName": "cloudcore",
    "description": "description",
    "email": "zhangshan@example.com",
    "englishName": "Zhangsan",
    "isHardTerminal": false,
    "name": "zhangsan",
    "number": "+99111283523475338",
    "phone": "177****0476",
    "signature": "signature",
    "title": "Project Manager",
    "type": "NORMAL_USER",
    "updateTime": 1554268817303,
    "vmrId": "912992631"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
