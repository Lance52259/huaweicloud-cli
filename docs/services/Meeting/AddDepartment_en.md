# AddDepartment

This API is used by an enterprise administrator to add a department. Up to 10 levels of departments with up to 100 sub-departments at each level can be added. By default, an enterprise can have up to 10,000 departments.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/dcs/corp/dept`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --deptName
    required    string    body    Department name.
    maxLength：128
    minLength：1
  --deptCode
    optional    string    body    Unique department code in the enterprise. If this parameter is carried, the actual value is used and cannot be changed.
    maxLength：32
  --designatedOutDeptCodes.[N]
    optional    array<string>    body    List of departments that can be accessed. This parameter is valid only when outPermission is set to DESIGNATED_DEPARTMENT. Up to 150 departments can be configured.
  --inPermission
    optional    string    body    Permissions of users in other departments for accessing details of uses in this department.
    * UNLIMITED: not restricted. This is the default value.
    * OPEN: Details of users in this department are accessible to other departments (regardless of others' permission configurations).
  --note
    optional    string    body    Remarks.
    maxLength：96
    minLength：0
  --outPermission
    optional    string    body    Permissions of users in this department for accessing details of uses in other departments.
    * UNLIMITED: not restricted.
    * ONLY_SELF: Users in this department can only query details about themselves.
    * SELF_AND_CHILD_DEPARTMENT: Users in the department can query details of the department and its sub-departments.
    * DESIGNATED_DEPARTMENT: Users in this department can query details of specific departments.
  --parentDeptCode
    optional    string    body    Parent department code. The default value is the root department code.
    Default value: 1.
    maxLength：32
  --sortLevel
    optional    integer    body    Department sequence number. A department with a smaller sequence number is displayed first.
    minimum: 1
    maximum: 10000
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting AddDepartment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting AddDepartment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "deptCode": "deptcode123456",
    "deptName": "Management Department",
    "designatedOutDeptCodes": [
      {}
    ],
    "inPermission": "UNLIMITED",
    "note": "Remark infomation.",
    "outPermission": "UNLIMITED",
    "parentDeptCode": "1",
    "sortLevel": 10000
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting AddDepartment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  value
    string    Response.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "value": "deptcode123456"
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
