# SearchMemberVmr

This API is used by an enterprise user to query cloud meeting rooms allocated to the user and the personal meeting ID.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/member/vmr`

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
    optional    string    query    Search criteria. Fuzzy search by cloud meeting room name or ID is supported.
  --specialVmr
    optional    boolean    query    Type of cloud meeting rooms to query. If the value is null, all types are queried.
    * false: personal meeting ID.
    * true: cloud meeting room.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchMemberVmr --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchMemberVmr --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "searchKey": "value",
    "specialVmr": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchMemberVmr --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Cloud meeting room ID.
    > It matches vmrID in the API for [[creating a meeting](https://support.huaweicloud.com/intl/us-en/api-meeting/meeting_21_0014.html)].
  data.[N].vmrId
    string    Fixed meeting ID of the cloud meeting room.
    > It matches vmrConferenceID in the response of calling the API for [[creating a meeting](https://support.huaweicloud.com/intl/us-en/api-meeting/meeting_21_0014.html)].
  data.[N].vmrName
    string    Cloud meeting room name.
  data.[N].gustPwd
    string    Guest password.
  data.[N].gustJoinUrl
    string    Link for guests to join the meeting.
  data.[N].chairPwd
    string    Host password.
  data.[N].chairJoinUrl
    string    Link for the host to join the meeting.
  data.[N].allowGustFirst
    boolean    Whether guests are allowed to join the cloud meeting room ahead of the host.
  data.[N].gustFirstNotice
    boolean    Whether to notify the cloud meeting room owner after the cloud meeting room is used.
  data.[N].vmrMode
    integer    Cloud meeting room mode.
    * 0: personal meeting ID.
    * 1: cloud meeting room.
    * 2: webinar.
  data.[N].vmrPkgId
    string    ID of the cloud meeting room package. This parameter is returned only for cloud meeting rooms.
  data.[N].vmrPkgName
    string    Name of the cloud meeting room package. This parameter is returned only for cloud meeting rooms.
  data.[N].vmrPkgParties
    integer    Number of concurrent participants in the cloud meeting room package. This parameter is returned only for cloud meeting rooms.
  data.[N].status
    integer    Cloud meeting room status.
    * 0: normal.
    * 1: disabled.
    * 2: unallocated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": {
    "allowGustFirst": true,
    "chairJoinUrl": null,
    "chairPwd": null,
    "gustFirstNotice": true,
    "gustJoinUrl": null,
    "gustPwd": null,
    "id": "a27ea4d4b75d4769822fa0978cce99eb",
    "status": 0,
    "vmrId": "f27ea4d4b75d4769822fa0978cce99eb",
    "vmrMode": 0,
    "vmrName": "vmrName",
    "vmrPkgId": "b27ea4d4b75d4769822fa0978cce99eb",
    "vmrPkgName": "vmrPkgName",
    "vmrPkgParties": 1
  },
  "limit": 5,
  "offset": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
