# ShowOrgRes

This API is used to query the resource usage of an enterprise as the enterprise administrator.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/management/orgRes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
```

## Examples

```bash
hcloud Meeting ShowOrgRes --cli-profile=profileName --X-Access-Token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  usedRecStorage
    number    Used recording storage space, in GB.
  usedAccountsCount
    integer    Number of concurrent participants that have been used.
  usedLiveCount
    integer    Used live broadcast resources.
  confCount
    integer    Total number of meetings on the current day.
  confLength
    integer    Total meeting duration on the current day.
  activeAttendeeCount
    integer    Number of active users on the current day.
  totalAttendeeCount
    integer    Total number of participants on the current day.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "activeAttendeeCount": "5",
  "confCount": "1",
  "confLength": "45",
  "totalAttendeeCount": "5",
  "usedAccountsCount": "5",
  "usedLiveCount": "0",
  "usedRecStorage": "0.0"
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
