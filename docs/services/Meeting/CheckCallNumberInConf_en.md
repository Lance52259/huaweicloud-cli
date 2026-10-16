# CheckCallNumberInConf

Scenario description: When a user cascades customers to quickly join a conference, query the phone to see if they are in the conference.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v2/mms/ncms/conferences/online/check-callnumber-in-conf`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --call_number
    required    string    query    call number
```

## Examples

```bash
hcloud Meeting CheckCallNumberInConf --cli-profile=profileName --X-Access-Token=value --call_number=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  in_conf
    boolean    Is it in the meeting
  conf_id
    string    meeting id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "conf_id": "969647670",
  "in_conf": true
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "MMC.000000003",
  "error_msg": "Invalid parameter"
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
  "error_code": "MMC.000000002",
  "error_msg": "Internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
