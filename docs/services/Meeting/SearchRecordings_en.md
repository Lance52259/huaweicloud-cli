# SearchRecordings

This API is used to query all recording files in the management domain of an administrator or query all recording files managed by a common user. If no query parameter is carried, recording files within the permissions scope are queried by default.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/management/record/files`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --X-Authorization-Type
    optional    string    header    Whether the request is sent from a third-party portal.
  --X-Site-Id
    optional    string    header    ID of the HCS Online site where the authentication is performed.
  --endDate
    required    integer    query    End time of the query, in milliseconds.
  --startDate
    required    integer    query    Start time of the query, in milliseconds.
  --limit
    optional    integer    query    Number of records to return. Default value: 20.
    Maximum value: 100.
  --offset
    optional    integer    query    Page index to return.
    Default value: 0.
  --queryAll
    optional    boolean    query    Whether to query meeting recordings of all users in your enterprise.
    > * This parameter is valid only when the login account is an enterprise administrator account.
    > * If the value is set to true, the userUUID parameter is invalid.
  --searchKey
    optional    string    query    The meeting topic, user who schedules the meeting, and meeting ID can be used as the keywords.
  --sortType
    optional    string    query    * ASC_StartTIME: Records are sorted by start time in ascending order.
    * DSC_StartTIME: Records are sorted by start time in descending order.
  --userUUID
    optional    string    query    UUID of users who schedule meetings. Only administrators have the permissions to query the UUID of all users in the same enterprise. Common users can only query their own UUID.
    The default value is the UUID of the login account.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchRecordings --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchRecordings --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "endDate": 1,
    "limit": 1,
    "offset": 1,
    "queryAll": true,
    "searchKey": "value",
    "sortType": "value",
    "startDate": 1,
    "userUUID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchRecordings --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].confUUID
    string    Meeting UUID.
  data.[N].confID
    string    Meeting ID.
  data.[N].url.[N]
    array<string>    URL for watching the recording file.
  data.[N].rcdTime
    integer    Recording duration, in seconds.
  data.[N].rcdSize
    integer    Recording file size, in MB.
  data.[N].subject
    string    Meeting topic.
  data.[N].scheduserName
    string    User who schedules the meeting.
  data.[N].startTime
    string    Meeting start time.
  data.[N].isDecodeFinish
    boolean    Whether the recording file is transcoded.
  data.[N].decodeEndTime
    integer    Estimated time when transcoding of a recording file will complete.
  data.[N].available
    boolean    Whether the recording file can be played.
  data.[N].recordAuthType
    integer    Recording authentication mode. This parameter is valid only when recordType is set to 2 or 3.
    * 0: Users who obtain the link of the recording can watch or download the recording.
    * 1: Only enterprise users can watch or download the recording.
    * 2: Only meeting participants can view and download the recording.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 3,
  "data": [
    {
      "available": "true",
      "confID": "912731059",
      "confUUID": "7206baf3595411eab96df9726995e579",
      "decodeEndTime": "1582804614871",
      "isDecodeFinish": true,
      "rcdSize": 35,
      "rcdTime": 741,
      "scheduserName": "Secretary Jin",
      "startTime": "2020-02-27 11:29",
      "subject": "Video conference02",
      "url": [
        "https://vod.meeting.huaweicloud.com/rse/rse/html/play/Mediaxplay.html?rseid=00028\u0026recordId=00028847-8164-4c7c-8045-ea6b9a356c30\u0026token=f10c2e956cee7875291d4bdab9a8ff3e7f89856e0c743159\u0026confID=7206baf3595411eab96df9726995e579\u0026isSecure=true"
      ]
    },
    {
      "available": "true",
      "confID": "912731059",
      "confUUID": "994eb0dc595311ea96aa558817f2e896",
      "decodeEndTime": "1582803369300",
      "isDecodeFinish": true,
      "rcdSize": 12,
      "rcdTime": 340,
      "scheduserName": "Secretary Jin",
      "startTime": "2020-02-27 11:23",
      "subject": "Video conference01",
      "url": [
        "https://vod.meeting.huaweicloud.com/rse/rse/html/play/Mediaxplay.html?rseid=00028\u0026recordId=00028397-428f-4a7b-8fb6-cf7429dc761d\u0026token=d4d78fbaaa1b24aedec3571ac007ea50beaa288f63603aa9\u0026confID=994eb0dc595311ea96aa558817f2e896\u0026isSecure=true"
      ]
    },
    {
      "available": "true",
      "confID": "912731059",
      "confUUID": "8402d614595211eab1ac0bea481dde1e",
      "decodeEndTime": "1582803031607",
      "isDecodeFinish": true,
      "rcdSize": 2,
      "rcdTime": 398,
      "scheduserName": "Secretary Jin",
      "startTime": "2020-02-27 11:15",
      "subject": "Video conference",
      "url": [
        "https://vod.meeting.huaweicloud.com/rse/rse/html/play/Mediaxplay.html?rseid=00028\u0026recordId=00028a4c-8258-4d5c-9fa7-c5b27609d8a6\u0026token=44a3413303867ff70bcce9f453e4d89553b43e97e534c0c1\u0026confID=8402d614595211eab1ac0bea481dde1e\u0026isSecure=true"
      ]
    }
  ],
  "limit": 20,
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
