# SearchDevices

This API is used by an enterprise administrator to query terminals in pages.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/corp/device`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --deptCode
    optional    string    query    Department ID. The default value is the root department.
    Default value: 1.
    maxLength：32
    minLength：0
  --enableSubDept
    optional    boolean    query    Whether to query sub-departments.
    Default value: true.
  --limit
    optional    integer    query    Number of records to be queried.
    Default value: 10.
  --model
    optional    string    query    Device model. The value is an enumerated type. Currently, only TE series hard terminals are supported. You can obtain the terminal models using the API in [[Obtaining All Terminal Models](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0092.html)].
    maxLength：128
    minLength：0
  --offset
    optional    integer    query    Query offset. If the value exceeds the maximum number of records available, records on the last page are returned.
  --searchKey
    optional    string    query    Search criteria. Fuzzy search by name and SN is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchDevices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchDevices --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "deptCode": "value",
    "enableSubDept": true,
    "limit": 1,
    "model": "value",
    "offset": 1,
    "searchKey": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchDevices --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].name
    string    Device name.
  data.[N].type
    string    Terminal type, which is used to distinguish Huawei-developed or third-party terminals.
  data.[N].model
    string    Device model. The value is an enumerated type. Currently, only TE series hard terminals are supported. You can obtain the terminal models using the API in [[Obtaining All Terminal Models](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)].
  data.[N].sn
    string    Terminal SN. The value can contain only numbers, letters, and underscores (_).
  data.[N].account
    string    Built-in account of the hard terminal.
  data.[N].number
    string    SIP number bound to the terminal.
  data.[N].prjCodeMode
    integer    Projection code generation mode.
    * 0: automatic mode.In this mode, the code complexity is controlled based on the IP address reported in the message. For a private IP address, a simple projection code is generated. For a public IP address, a complex projection code is generated.
    * 1: simple mode.
    * 2: complex mode.
  data.[N].deptCode
    string    Department code.
  data.[N].deptName
    string    Department name.
  data.[N].deptNamePath
    string    Department name path.
  data.[N].phone
    string    Mobile number.
  data.[N].country
    string    [[Country or region that the mobile number belongs to](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)].
  data.[N].email
    string    Email address.
  data.[N].description
    string    Terminal description.
  data.[N].status
    integer    Terminal status.
    * 0: normal.
    * 1: frozen.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "data": [
    {
      "account": "e27ea4d4b75d4769822fa0978cce99eb",
      "country": "chinaPR",
      "deptCode": "1",
      "deptName": "root department",
      "deptNamePath": "root department",
      "description": "description",
      "email": "email@huawei.com",
      "model": "TE10",
      "name": "938e581b45814d03bd9916753bccd4f9",
      "number": "+8657174147",
      "phone": "+86123456789",
      "prjCodeMode": 0,
      "sn": "lEDFM1aPsmVv0pOw82HzM8wGN6So4a",
      "status": 0,
      "type": "TE"
    },
    {
      "account": "4e983bf2d90d4cd5830b2a6cff975c21",
      "country": "chinaPR",
      "deptCode": "1",
      "deptName": "root department",
      "deptNamePath": "root department",
      "description": "description",
      "email": "email@huawei.com",
      "model": "TE10",
      "name": "1ce50758dbfe4e3aa3681ee7b3aea00d",
      "number": "+8657100155",
      "phone": "+86123456789",
      "prjCodeMode": 0,
      "sn": "iOQUx5licRyeaZt8l7NDNcbUgRayzf",
      "status": 0,
      "type": "TE"
    }
  ],
  "limit": 10,
  "offset": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "USG.000000002",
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
