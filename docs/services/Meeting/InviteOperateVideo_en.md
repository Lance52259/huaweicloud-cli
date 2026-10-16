# InviteOperateVideo

This API is used to invite a participant to enable or disable the camera as the host.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/mmc/control/conferences/participants/video`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Conference-Authorization
    required    string    header    Meeting control token, which is obtained through the API for [[obtaining a meeting control token](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0027.html)].
  --conferenceID
    required    string    query    Meeting ID.
  --participantID
    required    string    query    Participant ID, which can be obtained through the API for querying a participant ID.
  --status
    required    integer    body    Whether to invite a participant to enable the camera or invite a participant to disable the camera.
    0: Invite a participant to enable the camera.
    1: Invite a participant to disable the camera.
```

## Examples

1. Run `hcloud Meeting InviteOperateVideo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting InviteOperateVideo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "status": 1
  },
  "query": {
    "conferenceID": "value",
    "participantID": "value"
  }
}
```

```bash
hcloud Meeting InviteOperateVideo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 403)

```json
{
  "error_code": "MMC.111072117",
  "error_msg": "CONF_NOT_SUPPORT_INVITE_OPEN_VIDEO"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
