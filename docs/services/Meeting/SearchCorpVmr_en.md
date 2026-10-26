# SearchCorpVmr

This API is used by an enterprise administrator to query cloud meeting rooms in the enterprise by page.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/corp/vmr`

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
    optional    string    query    Search criteria. Fuzzy search based on the cloud meeting room name, cloud meeting room ID, and name of the user or hard terminal that the cloud meeting room is allocated to is supported.
  --status
    optional    integer    query    Cloud meeting room status. If the value is null, all cloud meeting rooms are queried.
    * 0: normal.
    * 1: disabled.
    * 2: unallocated.
  --vmrMode
    optional    integer    query    Cloud meeting room mode. If this parameter is left blank, the mode is cloud meeting room by default.
    - 1: cloud meeting room.
    - 2: webinar.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchCorpVmr --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchCorpVmr --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "searchKey": "value",
    "status": 1,
    "vmrMode": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchCorpVmr --cli-profile=profileName --cli-jsonInput=request.json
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
    > It matches vmrID in the API for [[creating a meeting](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0014.html)].
  data.[N].vmrId
    string    Fixed meeting ID of the cloud meeting room.
    > It matches vmrConferenceID in the response of calling the API for [[creating a meeting](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0014.html)].
  data.[N].vmrName
    string    Cloud meeting room name.
  data.[N].vmrPkgName
    string    Cloud meeting room package name.
  data.[N].vmrPkgParties
    integer    Number of concurrent participants in the cloud meeting room package.
  data.[N].maxAudienceParties
    integer    Maximum number of attendees (valid only for webinars).
  data.[N].member.id
    string    Department code.
  data.[N].member.mark
    string    Command output description corresponding to the ID, which is generally the name.
  data.[N].device.id
    string    Department code.
  data.[N].device.mark
    string    Command output description corresponding to the ID, which is generally the name.
  data.[N].status
    integer    Cloud meeting room status.
    * 0: normal.
    * 1: disabled.
    * 2: unallocated.
  data.[N].expireDate
    integer    Expiration timestamp, in milliseconds.
  data.[N].commercialMaxAudienceParties
    integer    Maximum number of attendees in commercial specifications (valid only for webinars).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": [
    {
      "commercialMaxAudienceParties": 1000,
      "device": {
        "id": "e27ea4d4b75d4769822fa0978cce99eb",
        "mark": "938e581b45814d03bd9916753bccd4f9"
      },
      "expireDate": 1666195200000,
      "id": "5162fa32dc7e47afafeee39a72a2eec3",
      "maxAudienceParties": 1000,
      "status": 0,
      "vmrId": "912992631",
      "vmrName": "vmrName",
      "vmrPkgName": "vmrPkgName",
      "vmrPkgParties": 2
    }
  ],
  "limit": 5,
  "offset": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
