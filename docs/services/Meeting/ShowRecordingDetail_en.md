# ShowRecordingDetail

This API is used to query details of a recording file.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/management/conferences/record/files`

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
    required    string    query    UUID of a meeting, which can be obtained by following the instructions provided in [[Querying the Recording File List](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0048.html)].
  --userUUID
    optional    string    query    UUID of the user (registered on the USG).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting ShowRecordingDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting ShowRecordingDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "confUUID": "value",
    "userUUID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting ShowRecordingDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  confUUID
    string    Meeting UUID.
  confID
    string    Meeting ID.
  url.[N]
    array<string>    URL for watching the recording file.
  rcdTime
    integer    Recording duration, in seconds.
  rcdSize
    integer    Recording file size, in MB.
  subject
    string    Meeting topic.
  scheduserName
    string    User who schedules the meeting.
  startTime
    string    Meeting start time.
  isDecodeFinish
    boolean    Whether the recording file is transcoded.
  decodeEndTime
    integer    Estimated time when transcoding of a recording file will complete.
  available
    boolean    Whether the recording file can be played.
  recordAuthType
    integer    Recording authentication mode. This parameter is valid only when recordType is set to 2 or 3.
    * 0: Users who obtain the link of the recording can watch or download the recording.
    * 1: Only enterprise users can watch or download the recording.
    * 2: Only meeting participants can view and download the recording.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "available": "true",
  "confID": "912731059",
  "confUUID": "7206baf3595411eab96df9726995e579",
  "decodeEndTime": "1582804614871",
  "isDecodeFinish": true,
  "rcdSize": 35,
  "rcdTime": 741,
  "recordAuthType": 2,
  "scheduserName": "Secretary Jin",
  "startTime": "2020-02-27 11:29",
  "subject": "Video conference02",
  "url": [
    "https://vod.meeting.huaweicloud.com/rse/rse/html/play/Mediaxplay.html?rseid=00028\u0026recordId=00028847-8164-4c7c-8045-ea6b9a356c30\u0026token=f10c2e956cee7875291d4bdab9a8ff3e7f89856e0c743159\u0026confID=7206baf3595411eab96df9726995e579\u0026isSecure=true"
  ]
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
