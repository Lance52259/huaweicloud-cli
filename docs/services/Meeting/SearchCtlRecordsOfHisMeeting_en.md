# SearchCtlRecordsOfHisMeeting

This API is used to query meeting control records of a specific historical meeting.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/management/conferences/history/confCtlRecord`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchCtlRecordsOfHisMeeting --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchCtlRecordsOfHisMeeting --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchCtlRecordsOfHisMeeting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
