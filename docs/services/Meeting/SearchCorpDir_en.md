# SearchCorpDir

This API is used by an enterprise user or administrator to query the corporate directory.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/abs/users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --deptCode
    optional    string    query    Department code.
    maxLength：32
    minLength：0
  --limit
    optional    integer    query    Number of records to be queried.
    Default value: 10.
  --offset
    optional    integer    query    Query offset. If the value exceeds the maximum number of records available, records on the last page are returned.
    Default value: 0.
  --querySubDept
    optional    boolean    query    Whether to query users in lower-level departments.
    Default value: true.
  --searchKey
    optional    string    query    Search criteria. Fuzzy search by account, name, mobile number, and email address is supported.
  --searchScope
    optional    string    query    Search scope:
    * NORMAL_USER: common users. Common user data is returned. (In the response, the value of isHardTerminal is false and the value of type is NORMAL_USER.)
    * HARD_TERMINAL: hard terminal users. Response:
      Whiteboard users (In the response, the value of isHardTerminal is false and the value of type is WHITE_BOARD.)
      Hard terminal users (In the response, the value of isHardTerminal is true and the value of type is HARD_TERMINAL.)IdeaHub users (In the response, the value of isHardTerminal is false and the value of type is IDEA_HUB_MEMBER.)
    * ALL: all users.
    Default value: ALL.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchCorpDir --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchCorpDir --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "deptCode": "value",
    "limit": 1,
    "offset": 1,
    "querySubDept": true,
    "searchKey": "value",
    "searchScope": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchCorpDir --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  offset
    integer    Number of the query start page. The value starts from 0.
  limit
    integer    Number of records displayed per page.
    Default value: 10.
  count
    integer    Total number of records.
  data.[N].id
    string    User ID.
  data.[N].statusCode
    integer    When user details are queried, the response varies depending on the scenario.
    * 0: If the query is successful and the user information has changed, the new user information is returned in the response.
    * 1: If the query is successful and the user information has not changed, only the user ID is returned in the response.
    * 2: The user does not exist.
    * 3: No permissions to query the user.
  data.[N].account
    string    User account.
  data.[N].name
    string    Name of the user.
  data.[N].englishName
    string    English name of the user.
  data.[N].email
    string    Email address.
  data.[N].phone
    string    Mobile number.
  data.[N].deptName
    string    Department that the user belongs to.
  data.[N].number
    string    SIP number.
  data.[N].updateTime
    integer    Time when the user information was last updated.
  data.[N].isHardTerminal
    boolean    Whether the account is a hard terminal account.
  data.[N].vmrId
    string    Personal meeting ID.
  data.[N].signature
    string    User signature.
  data.[N].title
    string    Job title.
  data.[N].description
    string    User description.
  data.[N].hidePhone
    boolean    Whether to hide the user's mobile number. If the value is true, the mobile number of the user is not returned when other users query the user.
  data.[N].type
    string    User type:
    * NORMAL_USER: common user.
    * HARD_TERMINAL: hard terminal user.
    * WHITE_BOARD: third-party whiteboard.
    * HW_VISION_MEMBER: smart TV.
    * IDEA_HUB_MEMBER: IdeaHub user.
  data.[N].deptCodes.[N]
    array<string>    Department code list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": [
    {
      "account": "userAccount",
      "deptCodes": [
        "1"
      ],
      "deptName": "cloudcore",
      "description": "xxx",
      "email": "example@example.com",
      "englishName": "username",
      "isHardTerminal": false,
      "name": "username",
      "number": "+86555555",
      "phone": "177****0476",
      "signature": "username",
      "title": "project manager",
      "type": "NORMAL_USER",
      "updateTime": 1554268817303,
      "vmrId": "912992631"
    }
  ],
  "limit": 5,
  "offset": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
