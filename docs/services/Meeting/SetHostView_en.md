# SetHostView

This API is used by the host to view multiple participants in turn, view continuous presence, or focus on one participant. Currently, this API applies only to the scenario where the host joins the meeting using a hard terminal.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/mmc/control/conferences/chairView`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Conference-Authorization
    required    string    header    Meeting control token, which is obtained through the API for [[obtaining a meeting control token](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0027.html)].
  --conferenceID
    required    string    query    Meeting ID.
  --viewType
    required    integer    body    Operation type.
    * 0: The host views participants in turn.
    * 1: The host views continuous presence.
    * 2: The host focuses a participant.
  --participantID
    optional    string    body    ID of the participant to view.
    This parameter is mandatory when viewType is set to 2.
  --status
    optional    integer    body    This parameter is mandatory when viewType is set to 0.
    * 0: Stop broadcasting participants in turn.
    * 1: Start broadcasting participants in turn.
  --switchTime
    optional    integer    body    This parameter is mandatory when viewType is set to 0.
    Interval for displaying participants in turn, in seconds.
    Value range: 10 to 120. Default value: 10.
```

## Examples

1. Run `hcloud Meeting SetHostView --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SetHostView --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "participantID": "value",
    "status": 1,
    "switchTime": 1,
    "viewType": 1
  },
  "query": {
    "conferenceID": "value"
  }
}
```

```bash
hcloud Meeting SetHostView --cli-profile=profileName --cli-jsonInput=request.json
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
