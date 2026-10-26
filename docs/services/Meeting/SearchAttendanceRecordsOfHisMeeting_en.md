# SearchAttendanceRecordsOfHisMeeting

This API is used to query participant records of a specific historical meeting.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/management/conferences/history/confAttendeeRecord`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --X-Authorization-Type
    optional    string    header    ‘Whether the request is sent from a third-party portal.’
  --X-Site-Id
    optional    string    header    ID of the HCS Online site where the authentication is performed.
  --confUUID
    required    string    query    Meeting UUID.
  --limit
    optional    integer    query    Number of records to return. The default value is 20 and the maximum value is 500.
  --offset
    optional    integer    query    Record index to return. The value must be greater than or equal to 0. Default value: 0.
  --searchKey
    optional    string    query    Keyword string used for query.
  --userUUID
    optional    string    query    UUID of the user (registered on the USG).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchAttendanceRecordsOfHisMeeting --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchAttendanceRecordsOfHisMeeting --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "confUUID": "value",
    "limit": 1,
    "offset": 1,
    "searchKey": "value",
    "userUUID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchAttendanceRecordsOfHisMeeting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  offset
    integer    Record index.
  limit
    integer    Number of records on each page.
  count
    integer    Total number of records.
  data.[N].displayName
    string    Name of of the participant.
  data.[N].callNumber
    string    Phone number of the participant.
  data.[N].deviceType
    string    Device type.
  data.[N].joinTime
    integer    UTC time when the participant joined the meeting, in milliseconds.
  data.[N].leftTime
    integer    UTC time when the participant left the meeting, in milliseconds.
  data.[N].mediaType
    string    Media type.
  data.[N].deptName
    string    Department name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": [
    {
      "callNumber": "+991116006724",
      "deptName": "Enterprise collaborative cloud service project group",
      "deviceType": "MCU",
      "displayName": "Secretary Jin",
      "joinTime": 1585711520134,
      "leftTime": 1585711525132,
      "mediaType": "Video",
      "operateCode": "PC Client"
    }
  ],
  "limit": 10,
  "offset": 0
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "MMC.118000001",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "MMC.11070003",
  "error_msg": "CONF_EXCEPTION"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
