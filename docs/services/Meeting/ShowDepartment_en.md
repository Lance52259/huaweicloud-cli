# ShowDepartment

This API is used to query department information by department code.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/abs/departments/{{dept_code}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --dept_code
    required    string    path    Department code. The value can contain 1 to 128 characters.
```

## Examples

```bash
hcloud Meeting ShowDepartment --cli-profile=profileName --X-Access-Token=value --dept_code=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  deptCode
    string    Department code.
  deptName
    string    Department name.
  isLeafNodes
    boolean    Whether the department is a leaf node, that is, the department does not have sub-departments.
  childDepts.[N].deptCode
    string    Department code.
  childDepts.[N].deptName
    string    Department name.
  childDepts.[N].isLeafNodes
    boolean    Whether the department is a leaf node, that is, the department does not have sub-departments.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "childDepts": [
    {
      "deptCode": "rSD4S",
      "deptName": "Sub department1",
      "isLeafNodes": true
    },
    {
      "deptCode": "OFFNk",
      "deptName": "Sub department2",
      "isLeafNodes": false
    },
    {
      "deptCode": "ccYgH",
      "deptName": "Sub department3",
      "isLeafNodes": true
    }
  ],
  "deptCode": "1",
  "deptName": "root department",
  "isLeafNodes": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
