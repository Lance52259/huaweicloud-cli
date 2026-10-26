# SearchCorpAdmins

This API is used to query enterprise administrators in pages.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/corp/admin`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --limit
    optional    integer    query    Number of records to be queried.
    Default value: 10.
  --offset
    optional    integer    query    Query offset. If the value exceeds the maximum number of records available, records on the last page are returned.
  --searchKey
    optional    string    query    Search criteria. Fuzzy search by name, mobile number, email address, account, and third-party account is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchCorpAdmins --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchCorpAdmins --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "searchKey": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchCorpAdmins --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].account
    string    Administrator account.
  data.[N].name
    string    Administrator name.
  data.[N].adminType
    integer    Administrator type.
    0: default administrator.
    1: common administrator.
  data.[N].email
    string    Email address.
  data.[N].phone
    string    Mobile number.
  data.[N].country
    string    [[Country or region that the mobile number belongs to](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)].
  data.[N].dept.deptCode
    string    Department code.
  data.[N].dept.corpId
    string    Enterprise ID.
  data.[N].dept.deptName
    string    Department name.
  data.[N].dept.deptNamePath
    string    Department name path.
  data.[N].dept.parentDeptCode
    string    Parent department code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "data": [
    {
      "account": "13472b99a2674802afd4afc6ee645beb",
      "adminType": 1,
      "country": "chinaPR",
      "dept": {
        "corpId": "8374",
        "deptCode": "1",
        "deptName": "8eb1c2acd96346938a6b6d10e7d29e06",
        "deptNamePath": "8eb1c2acd96346938a6b6d10e7d29e06",
        "parentDeptCode": null
      },
      "email": "email@huawei.com",
      "id": "3276627b02c044aea9ed9955655fa3a6",
      "name": "pZKK1eI4I1JXXeYMaENF7swEGJSUfADY",
      "phone": "+86123456789"
    },
    {
      "account": "df6b0ef1a53344f4afaeed86b800bfad",
      "adminType": 1,
      "country": "chinaPR",
      "dept": {
        "corpId": "8374",
        "deptCode": "1",
        "deptName": "8eb1c2acd96346938a6b6d10e7d29e06",
        "deptNamePath": "8eb1c2acd96346938a6b6d10e7d29e06",
        "parentDeptCode": null
      },
      "email": "email@huawei.com",
      "id": "e1e50f4194f44cc985f143c9f48769cf",
      "name": "pZKK1eI4I1JXXeYMaENF7swEGJSUfADY",
      "phone": "+86123456789"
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
