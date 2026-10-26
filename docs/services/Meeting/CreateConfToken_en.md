# CreateConfToken

This API is used to obtain the meeting control authorization token of an ongoing meeting. (For a meeting that has not started, this API fails to be call.) A token is valid for half an hour.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/control/conferences/token`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Login-Type
    required    integer    header    Request type.
    * 1: The value is fixed at 1.
  --X-Password
    required    string    header    Host password.
    The value is obtained from the response for creating the meeting.
    In the meeting control token keep-alive scenario, the meeting password does not need to be carried.
  --X-Conference-Authorization
    optional    string    header    If this parameter is carried, the message is a keepalive message. If the session has expired and the request contains a password, re-authentication is performed and a new session ID is returned.
    This header field is encoded using BASE64.
  --X-Nonce
    optional    string    header    Temporary nonce token of a user.
  --conferenceID
    required    string    query    Meeting ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting CreateConfToken --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting CreateConfToken --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "conferenceID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting CreateConfToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.token
    string    Meeting control token.
  data.tmpWsToken
    string    Token for setting up a WebSocket connection. This parameter is mandatory when the WebSocket connection is successful.
  data.wsURL
    string    URL for setting up a WebSocket connection.
  data.role
    integer    Participant roles. Enumerated values:
    * 0: host.
    * 1: guest.
  data.expireTime
    integer    UTC time when the session expires, in milliseconds.
  data.userID
    string    ID of the user who schedules the meeting.
  data.orgID
    string    ID of the enterprise that the meeting belongs to.
  data.participantID
    string    Site ID returned after a terminal joins the meeting.
  data.confTokenExpireTime
    integer    Time when the meeting control token expires, in seconds.
  data.vmrCurrentConfID
    string    ID of the cloud meeting room used to hold the meeting.
  data.supportNotifyType.[N]
    array<string>    Type of WebSocket messages to be pushed.
  addressToken
    string    Temporary token for querying the corporate directory.
  gloablPublicIP
    string    External IP address of the meeting service global region.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "addressToken": "cnrWgVRDFvdEi3VAUB5qFO5zmiNZiFCmnxQz",
  "data": {
    "confTokenExpireTime": 1800,
    "expireTime": 1582189609629,
    "orgID": "40454",
    "supportNotifyType": [
      "INCREMENT"
    ],
    "tmpWsToken": "1304f1e731510954c82c3af886a69f78ba0a7b8ade84d087",
    "token": "7e4c72a1fb744b8bc15a4b29be0b585151e508225a33c219",
    "userID": "ff80808167ef1edf0167f339533d05a6",
    "vmrCurrentConfID": "914346822",
    "wsURL": "wss://r1.meeting.huaweicloud.com"
  },
  "gloablPublicIP": "bmeeting.huaweicloud.com"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
