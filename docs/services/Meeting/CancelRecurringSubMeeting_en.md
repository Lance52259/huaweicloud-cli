# CancelRecurringSubMeeting

This API is used to cancel a recurring meeting.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `DELETE /v1/mmc/management/conferences/cyclesubconf`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --X-Authorization-Type
    optional    string    header    Whether the request is sent from a third-party portal.
  --X-Site-Id
    optional    string    header    ID of the HCS Online site where the authentication is performed.
  --conferenceID
    required    string    query    Meeting ID.
  --type
    optional    integer    query    Operation type. The value 1 indicates that an ongoing meeting will be ended.
  --userUUID
    optional    string    query    UUID of the user (registered on the USG).
  --cycleSubConfIDs.[N]
    required    array<string>    body    List of IDs of recurring meetings to be canceled.
```

## Examples

1. Run `hcloud Meeting CancelRecurringSubMeeting --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting CancelRecurringSubMeeting --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cycleSubConfIDs": [
      {}
    ]
  },
  "query": {
    "conferenceID": "value",
    "type": 1,
    "userUUID": "value"
  }
}
```

```bash
hcloud Meeting CancelRecurringSubMeeting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
