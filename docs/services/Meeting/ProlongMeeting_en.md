# ProlongMeeting

This API is used to extend a meeting.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/mmc/control/conferences/duration`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Conference-Authorization
    required    string    header    Meeting control token, which is obtained through the API for [[obtaining a meeting control token](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0027.html)].
  --conferenceID
    required    string    query    Meeting ID.
  --auto
    required    integer    body    * 0: Extend the meeting by a custom duration.
    * 1: Huawei Cloud Meeting Management Platform automatically extends the meeting. (If no duration is specified, the meeting is extended by 15 minutes each time by default.)
  --duration
    optional    integer    body    Extension duration, in minutes.Default value: 15.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting ProlongMeeting --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting ProlongMeeting --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto": 1,
    "duration": 15
  },
  "query": {
    "conferenceID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting ProlongMeeting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 500)

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
