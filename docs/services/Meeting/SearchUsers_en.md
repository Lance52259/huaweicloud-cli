# SearchUsers

This API is used by an enterprise administrator to query enterprise users in pages.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/corp/member`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --adminType
    optional    integer    query    Administrator type.
    * 1: common administrator.
    * 2: non-administrator.
  --containsUnActive
    optional    boolean    query    Whether to query inactive terminals.
    Default value: false.
  --deptCode
    optional    string    query    Department code. If this parameter is not specified, all departments are queried.
  --enableRoom
    optional    boolean    query    Whether to enable the intelligent collaboration whiteboard function. If this parameter is not specified, all whiteboards are queried.
  --enableSubDept
    optional    boolean    query    Whether to query sub-departments.
    Default value: true.
  --isAsc
    optional    boolean    query    Whether to sort records in ascending order.
  --limit
    optional    integer    query    Number of records to be queried.
    Default value: 10.
  --offset
    optional    integer    query    Query offset. If the value exceeds the maximum number of records available, records on the last page are returned.
  --searchKey
    optional    string    query    Search criteria. Fuzzy search by name, mobile number, email address, account, and third-party user ID is supported.
  --sortField
    optional    string    query    Sort field.
    Constraints：
    * The value contains up to 64 characters.
    
    Options:
    * userType
    * adminType
    * ldapAccount
    * deptCode
    * status
    * sortLevel
  --status
    optional    integer    query    User status.
    * 0: normal.
    * 1: disabled.
    If this parameter is not specified, all users are queried.
  --userType
    optional    array<integer>    query    User type. If the request does not contain this parameter, common users are queried by default.
    * 2: common user.
    * 12: smart TV user.
    * 13：IdeaHub user.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchUsers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "adminType": 1,
    "containsUnActive": true,
    "deptCode": "value",
    "enableRoom": true,
    "enableSubDept": true,
    "isAsc": true,
    "limit": 1,
    "offset": 1,
    "searchKey": "value",
    "sortField": "value",
    "status": 1,
    "userType": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchUsers --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].userAccount
    string    Huawei Cloud Meeting account.
  data.[N].name
    string    User's name.
  data.[N].englishName
    string    English name.
  data.[N].phone
    string    Mobile number.
  data.[N].country
    string    Country or region that the mobile number belongs to.
  data.[N].email
    string    Email address.
  data.[N].vmrId
    string    Personal cloud meeting room ID.
  data.[N].deptCode
    string    Department code.
  data.[N].deptNamePath
    string    Department name path.
  data.[N].userType
    integer    User type.
    - 2：enterprise member.
  data.[N].adminType
    integer    Administrator type.
    * 0: default (super) administrator.
    * 1: common administrator.
    * 2: common enterprise member (This value is valid only when UserType is set to 2.)
  data.[N].signature
    string    Signature.
  data.[N].title
    string    Job title.
  data.[N].desc
    string    Remarks.
  data.[N].status
    integer    User status.
    * 0: normal.
    * 1: disabled.
  data.[N].sortLevel
    integer    Sequence number in the corporate directory. A smaller value indicates a higher position in the corporate directory.
  data.[N].hidePhone
    boolean    Whether to hide the mobile number.
  data.[N].thirdAccount
    string    Third-party user ID.
  data.[N].visionAccount
    string    Smart TV account.
  data.[N].license
    integer    License.
    * 0: commercial use.
    * 1: free trial.
  data.[N].activeTime
    integer    Activation time (UTC timestamp).
  data.[N].activeCodeExpireTime
    integer    Expiration time of the activation code, which is a UTC timestamp.
  data.[N].expireTime
    integer    Activation time (UTC timestamp).
  data.[N].activeCode
    string    Activation code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": [
    {
      "activeCode": null,
      "activeCodeExpireTime": null,
      "activeTime": 1601221696783,
      "adminType": 2,
      "country": "chinaPR",
      "deptCode": "1",
      "deptNamePath": "root department",
      "desc": "desc",
      "email": "email@huawei.com",
      "englishName": "englishName",
      "expireTime": null,
      "hidePhone": false,
      "id": "a7f78791553d4ec6b3a4b721f0946286",
      "license": 0,
      "name": "name",
      "phone": "+86123456789",
      "signature": "signature",
      "sortLevel": 10000,
      "status": 0,
      "thirdAccount": "thirdAccount",
      "title": "manager",
      "userAccount": "4036ca5e54d144d9b9e3ed25b9368d3a",
      "userType": 2,
      "visionAccount": null,
      "vmrId": "911150978"
    }
  ],
  "limit": 10,
  "offset": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "USG.000000002 ",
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
