# SearchDepartmentByName

This API is used by an enterprise administrator to query all departments by name.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/member/dept`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --deptName
    required    string    query    Department name.
    The value can contain 1 to 128 characters.
```

## Examples

```bash
hcloud Meeting SearchDepartmentByName --cli-profile=profileName --X-Access-Token=value --deptName=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].deptCode
    string    Department code, which is unique in an enterprise.
  [N].deptLevel
    integer    Department level.
  [N].deptName
    string    Department name.
  [N].deptNamePath
    string    Department name path.
  [N].isLeafNode
    boolean    Whether the department has sub-departments.
  [N].parentDeptCode
    string    ID of the parent department.
  [N].deptCodePath
    string    Department code path.
  [N].note
    string    Remarks.
  [N].corpId
    string    Enterprise ID.
  [N].inPermission
    string    Permissions of users in other departments for accessing details of uses in this department.
  [N].outPermission
    string    Permissions of users in this department for accessing details of uses in other departments.
  [N].designatedOutDeptCodes.[N].id
    string    Department code.
  [N].designatedOutDeptCodes.[N].mark
    string    Command output description corresponding to the ID, which is generally the name.
  [N].sortLevel
    integer    Department sequence number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "corpId": "34733",
    "deptCode": "deptcode123456",
    "deptCodePath": "1#deptcode123456",
    "deptLevel": 2,
    "deptName": "Management Department",
    "deptNamePath": "root department",
    "designatedOutDeptCodes": [
      {
        "id": "1",
        "mark": "root department"
      }
    ],
    "inPermission": "UNLIMITED",
    "isLeafNode": true,
    "note": "Remark infomation",
    "outPermission": "DESIGNATED_DEPARTMENT",
    "parentDeptCode": "1",
    "sortLevel": 10000
  }
]
```
### Error response example (HTTP 400)

```json
{
  "error_code": "USG.000000003",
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
