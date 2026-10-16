# SearchCtlRecordsOfHisMeeting

This API is used to query meeting control records of a specific historical meeting.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/management/conferences/history/confCtlRecord`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --X-Authorization-Type
    optional    string    header    ‘Whether the request is sent from a third-party portal.’
  --X-Site-Id
    optional    string    header    ID of the HCS Online site where the authentication is performed.
  --confUUID
    required    string    query    Meeting UUID.
  --limit
    optional    integer    query    Number of records to return. The default value is 20 and the maximum value is 500.
  --offset
    optional    integer    query    Record index to return. The value must be greater than or equal to 0. Default value: 0.
  --userUUID
    optional    string    query    UUID of the user (registered on the USG).
```

## Examples

1. Run `hcloud Meeting SearchCtlRecordsOfHisMeeting --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchCtlRecordsOfHisMeeting --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "confUUID": "value",
    "limit": 1,
    "offset": 1,
    "userUUID": "value"
  }
}
```

```bash
hcloud Meeting SearchCtlRecordsOfHisMeeting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  offset
    integer    Record index.
  limit
    integer    Number of records on each page.
  count
    integer    Total number of records.
  data.[N].operateTime
    integer    UTC time when an operation was performed, in milliseconds.
  data.[N].operateSource
    string    Operation source.
  data.[N].operator
    string    Operator.
  data.[N].operateCode
    string    Operation description.
  data.[N].operationObject
    string    Operation object.
  data.[N].operateResult
    string    Operation result.
  data.[N].detail
    string    Operation details.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 3,
  "data": [
    {
      "detail": "",
      "operateCode": "Enable voice activation.",
      "operateResult": "Successful",
      "operateSource": "MCU",
      "operateTime": "1585711513321",
      "operator": "MCU"
    },
    {
      "detail": "",
      "operateCode": "Mute participants.",
      "operateResult": "Successful",
      "operateSource": "MCU",
      "operateTime": "1585711520129",
      "operationObject": "67bb8fcf73c811ea990517eba19e344e",
      "operator": "MCU"
    },
    {
      "detail": "",
      "operateCode": "Request the floor.",
      "operateResult": "Successful",
      "operateSource": "Conference System",
      "operateTime": "1585713370045",
      "operationObject": "autoStopConfAllLeft",
      "operator": "Conference System"
    }
  ],
  "limit": 10,
  "offset": 0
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
