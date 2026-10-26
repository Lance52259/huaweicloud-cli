# SearchCorp

This API is used by an SP administrator to query enterprises in pages.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/sp/corp`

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
    Default value: 0.
  --searchKey
    optional    string    query    Search criteria. Fuzzy search by name, mobile number, email address, and account is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchCorp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchCorp --skeleton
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
hcloud Meeting SearchCorp --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].basicInfo.name
    string    Enterprise name.
  data.[N].basicInfo.phone
    string    Phone number.
  data.[N].basicInfo.country
    string    Country or region that the mobile number belongs to.
  data.[N].basicInfo.fax
    string    Fax number.
  data.[N].basicInfo.email
    string    Email address.
  data.[N].basicInfo.address
    string    Address.
  data.[N].basicInfo.description
    string    Remarks.
  data.[N].basicInfo.spId
    string    ID of the SP that the enterprise belongs to.
  data.[N].adminInfo.id
    string    User ID.
  data.[N].adminInfo.account
    string    Administrator account.
  data.[N].adminInfo.name
    string    Administrator name.
  data.[N].adminInfo.adminType
    integer    Administrator type.
    - 0: default administrator.
    - 1: common administrator.
  data.[N].adminInfo.email
    string    Email address.
  data.[N].adminInfo.phone
    string    Phone number.
  data.[N].adminInfo.country
    string    Country of phone number.
  data.[N].resInfo.corpVcRes.vmrPkgList.[N].vmrPkgId
    string    ID of the cloud meeting room package.
  data.[N].resInfo.corpVcRes.vmrPkgList.[N].vmrName
    string    Name of a cloud meeting room package.
  data.[N].resInfo.corpVcRes.vmrPkgList.[N].vmrPkgParties
    integer    Number of concurrent participants in the cloud meeting room package.
  data.[N].resInfo.corpVcRes.vmrPkgList.[N].vmrPkgCount
    integer    Number of cloud meeting room packages of this specification.
  data.[N].resInfo.corpVcRes.vmrPkgList.[N].vmrPkgUsedCount
    integer    Number of allocated cloud meeting room packages of this specification.
  data.[N].resInfo.corpVcRes.te1080pHardCount
    integer    Number of 1080p hard terminal access accounts.
  data.[N].resInfo.corpVcRes.te720pHardCount
    integer    Number of 720p hard terminal access accounts.
  data.[N].resInfo.corpVcRes.teSoftCount
    integer    Number of user accounts.
  data.[N].resInfo.corpVcRes.roomCount
    integer    Number of whiteboard access accounts.
  data.[N].resInfo.corpVcRes.recordCapability
    integer    Recording storage space, in GB.
  data.[N].resInfo.corpVcRes.confCallCount
    integer    Number of concurrent participants.
  data.[N].resInfo.corpVcRes.liveCount
    integer    Number of live broadcast ports.
  data.[N].resInfo.corpVcRes.thirdPartyHardCount
    integer    Number of third-party hard terminal access accounts.
  data.[N].resInfo.corpVcRes.hwVisionCount
    integer    Number of smart TV access accounts.
  data.[N].resInfo.corpVcRes.ideaHubCount
    integer    Number of IdeaHub access accounts.
  data.[N].groupDTO.groupId
    string    Group ID.
  data.[N].groupDTO.groupName
    string    Group name.
  data.[N].id
    string    Enterprise ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": {
    "adminInfo": {
      "account": "zhangsan@corp",
      "adminType": 0,
      "country": "chinaPR",
      "email": "zhangsan@huawei.com",
      "id": "58eed901985149899b966242e0a7d644",
      "name": "zhangsan",
      "phone": "+86191****9092"
    },
    "basicInfo": {
      "address": "Hangzhou China",
      "country": "chinaPR",
      "description": "description",
      "email": "zhangsan@huawei.com",
      "fax": "+123456789",
      "name": "Huawei Technologies",
      "phone": "+86191****9092",
      "spId": "8a8d1384700be6870170117caca923af"
    },
    "groupDTO": {
      "groupId": "297e87ec7713734b01771458c2d80000",
      "groupName": "test_group"
    },
    "id": 818803911,
    "resInfo": {
      "corpVcRes": {
        "confCallCount": 100,
        "hwVisionCount": 0,
        "ideaHubCount": 0,
        "liveCount": 0,
        "recordCapability": 0,
        "roomCount": 0,
        "te1080pHardCount": 100,
        "te720pHardCount": 100,
        "teSoftCount": 100,
        "thirdPartyHardCount": 100,
        "vmrPkgList": [
          {
            "vmrName": "Large cloud meeting room-50 parties",
            "vmrPkgCount": 10,
            "vmrPkgId": "ff808081699b56cb0169c411a0980152",
            "vmrPkgParties": 50,
            "vmrPkgUsedCount": 0
          }
        ]
      }
    }
  },
  "limit": 5,
  "offset": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
