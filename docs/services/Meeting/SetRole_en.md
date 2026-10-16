# SetRole

This API is used to apply for or relinquish the host role. Guests can apply to be the host, and the host can relinquish the host role.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/mmc/control/conferences/participants/role`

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
    required    string    query    Participant ID.
  --applyChair
    required    integer    body    * 1: Apply to be the host.
    * 0: Relinquish the host role.
  --chairmanPwd
    optional    string    body    Host password. This parameter is mandatory if a participant applies to be the host.
```

## Examples

1. Run `hcloud Meeting SetRole --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SetRole --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "applyChair": 1,
    "chairmanPwd": "value"
  },
  "query": {
    "conferenceID": "value",
    "participantID": "value"
  }
}
```

```bash
hcloud Meeting SetRole --cli-profile=profileName --cli-jsonInput=request.json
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
