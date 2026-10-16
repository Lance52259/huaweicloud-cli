# ShowDeptAndChildDept

This API is used by an enterprise administrator to query a department and its level-1 sub-departments.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/member/dept/{{dept_code}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --dept_code
    required    string    path    Department code. The code of the root department is 1.
    The value can contain up to 32 characters.
```

## Examples

```bash
hcloud Meeting ShowDeptAndChildDept --cli-profile=profileName --X-Access-Token=value --dept_code=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  corpId
    string    Enterprise ID.
  deptCode
    string    Department code.
  deptLevel
    integer    Department level.
  deptName
    string    Department name.
  deptNamePath
    string    Department name path.
  isLeafNode
    boolean    Whether the department has sub-departments.
  parentDeptCode
    string    ID of the parent department.
  deptCodePath
    string    Department code path.
  note
    string    Remarks.
  inPermission
    string    Permissions of users in other departments for accessing details of uses in this department.
  outPermission
    string    Permissions of users in this department for accessing details of uses in other departments.
  designatedOutDeptCodes.[N].id
    string    Department code.
  designatedOutDeptCodes.[N].mark
    string    Command output description corresponding to the ID, which is generally the name.
  childDepts.[N].deptCode
    string    Department code, which is unique in an enterprise.
  childDepts.[N].deptLevel
    integer    Department level.
  childDepts.[N].deptName
    string    Department name.
  childDepts.[N].deptNamePath
    string    Department name path.
  childDepts.[N].isLeafNode
    boolean    Whether the department has sub-departments.
  childDepts.[N].parentDeptCode
    string    ID of the parent department.
  childDepts.[N].deptCodePath
    string    Department code path.
  childDepts.[N].note
    string    Remarks.
  childDepts.[N].corpId
    string    Enterprise ID.
  childDepts.[N].inPermission
    string    Permissions of users in other departments for accessing details of uses in this department.
  childDepts.[N].outPermission
    string    Permissions of users in this department for accessing details of uses in other departments.
  childDepts.[N].designatedOutDeptCodes.[N].id
    string    Department code.
  childDepts.[N].designatedOutDeptCodes.[N].mark
    string    Command output description corresponding to the ID, which is generally the name.
  childDepts.[N].sortLevel
    integer    Department sequence number.
  sortLevel
    integer    Department sequence number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "childDepts": [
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
  ],
  "corpId": "34733",
  "deptCode": "1",
  "deptCodePath": "1",
  "deptLevel": 1,
  "deptName": "root department",
  "deptNamePath": "deptNamePath",
  "designatedOutDeptCodes": [],
  "inPermission": "UNLIMITED",
  "isLeafNode": false,
  "note": null,
  "outPermission": "UNLIMITED",
  "parentDeptCode": null,
  "sortLevel": 1000
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "USG.201030000",
  "error_msg": "The department does not exist.",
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
