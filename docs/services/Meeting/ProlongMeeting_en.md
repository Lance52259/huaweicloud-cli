# ProlongMeeting

This API is used to extend a meeting.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/mmc/control/conferences/duration`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Meeting ProlongMeeting --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting ProlongMeeting --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auto": 1,
    "duration": 1
  },
  "query": {
    "conferenceID": "value"
  }
}
```

```bash
hcloud Meeting ProlongMeeting --cli-profile=profileName --cli-jsonInput=request.json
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
