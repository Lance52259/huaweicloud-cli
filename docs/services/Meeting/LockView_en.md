# LockView

This API is used to lock or unlock the video source of an online participant who joins the meeting using a hard terminal.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/mmc/control/conferences/lockView`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Conference-Authorization
    required    string    header    Meeting control token, which is obtained through the API for [[obtaining a meeting control token](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0027.html)].
  --conferenceID
    required    string    query    Meeting ID.
  --participantID
    required    string    query    Participant ID.
  --participantID
    required    string    body    ID of the participant whose video source is locked.
  --status
    required    integer    body    * 0: Unlock the video source.
    * 1: Lock the video source.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting LockView --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting LockView --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "participantID": "af50e9e63b4111ea9668df997d1c89da",
    "status": 2
  },
  "query": {
    "conferenceID": "value",
    "participantID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting LockView --cli-profile=profileName --cli-jsonInput=request.json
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
