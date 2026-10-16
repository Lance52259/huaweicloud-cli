# ShowRegionInfoOfMeeting

This API is used to query details about the region where a meeting is held. If the meeting does not exist or has not started, the corresponding error code is returned.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/management/conferences/region/info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --conferenceID
    required    string    query    Meeting ID.
```

## Examples

```bash
hcloud Meeting ShowRegionInfoOfMeeting --cli-profile=profileName --conferenceID=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  regionIP
    string    Public IP address of the region where the meeting is held.
  regionUrl
    string    Public network domain name of the region where the meeting is held.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "regionIP": "100.94.23.40",
  "regionUrl": "r1.meeting.huaweicloud.com"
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
