# CancelRecurringSubMeeting

This API is used to cancel a recurring meeting.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `DELETE /v1/mmc/management/conferences/cyclesubconf`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting CancelRecurringSubMeeting --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting CancelRecurringSubMeeting --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting CancelRecurringSubMeeting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
