# InviteWithPwd

This API is used to invite a participant to a meeting using a meeting ID and password.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/mmc/control/conferences/inviteWithPwd`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --conferenceID
    required    string    query    Meeting ID.
  --callNum
    required    string    body    SIP number or mobile number of the invited participant.
  --confID
    required    string    body    ID of the current meeting.
  --pwd
    required    string    body    Meeting password (host or guest password).
  --isNotOverlayPidName
    optional    boolean    body    Whether site names are not superimposed.
  --numBelongsType
    optional    integer    body    * 0: local number.
    * 1: trunk number.
  --orgID
    optional    string    body    ID of the enterprise that the invited participant belongs to.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting InviteWithPwd --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting InviteWithPwd --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "callNum": "+99111252013982656",
    "confID": "914067448",
    "isNotOverlayPidName": "0",
    "numBelongsType": "0",
    "orgID": "string",
    "pwd": "123458"
  },
  "query": {
    "conferenceID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting InviteWithPwd --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
