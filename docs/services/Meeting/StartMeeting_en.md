# StartMeeting

This API is used to activate a meeting using the meeting ID and host password.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/mmc/management/conferences/start`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --conferenceID
    required    string    body    Meeting ID.
  --password
    required    string    body    Host password.
```

## Examples

```bash
hcloud Meeting StartMeeting --cli-profile=profileName --X-Access-Token=value --conferenceID=value --password=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  uuid
    string    UUID of the meeting host.
  regionIP
    string    Public IP address of the region.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
