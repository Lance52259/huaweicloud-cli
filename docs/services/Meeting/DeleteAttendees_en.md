# DeleteAttendees

This API is used to remove participants in a meeting.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/mmc/control/conferences/attendees/delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Conference-Authorization
    required    string    header    Meeting control token, which is obtained through the API for [[obtaining a meeting control token](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0027.html)].
  --conferenceID
    required    string    query    Meeting ID.
  --bulkDelAttendInfo.[N].number
    required    string    body    Participant number.
  --bulkDelAttendInfo.[N].participantID
    optional    string    body    Participant ID. This parameter is mandatory for participants who have joined the meeting.
```

## Examples

1. Run `hcloud Meeting DeleteAttendees --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting DeleteAttendees --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bulkDelAttendInfo": [
      {
        "number": "value",
        "participantID": "value"
      }
    ]
  },
  "query": {
    "conferenceID": "value"
  }
}
```

```bash
hcloud Meeting DeleteAttendees --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
