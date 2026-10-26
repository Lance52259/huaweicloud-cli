# ListOnlineConfAttendee

This interface is used to query the online attendee information of a specified conference.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/management/conferences/online/conf-attendee`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --conf_id
    required    string    query    conf ID
  --limit
    optional    integer    query    Number of attendee records returned, maximum 500
  --offset
    optional    integer    query    Query offset
  --search_key
    optional    string    query    Query conditions, support third-account query return
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting ListOnlineConfAttendee --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting ListOnlineConfAttendee --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "conf_id": "value",
    "limit": 1,
    "offset": 1,
    "search_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting ListOnlineConfAttendee --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].participant_id
    string    Participant ID
  data.[N].name
    string    Participant ID
  data.[N].call_number
    string    phone
  data.[N].role
    integer    Roles in the conference, the enumeration values ​​are as follows： 1：Chairman 0：Guest
  data.[N].third_account
    string    Open scenarios identify third-party account information
  data.[N].account
    string    User Account
  data.[N].user_id
    string    User UUID
  offset
    integer    Query offset.
  limit
    integer    Number of queried records.
  count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": [
    {
      "account": "Auto-5ee7fc8cc06d470db323f1c4ca4f914e",
      "call_number": "+86571353301597769",
      "name": "wusan",
      "participant_id": "afa4157fa71611ef8f3fc33c80df3afd",
      "role": 1,
      "third_account": "wusanliu",
      "user_id": "17486137a62f47138b01ca53e9e1de79"
    }
  ],
  "limit": 20,
  "offset": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "MMC.111070005",
  "error_msg": "CONF_DATA_NOT_FOUND"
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
