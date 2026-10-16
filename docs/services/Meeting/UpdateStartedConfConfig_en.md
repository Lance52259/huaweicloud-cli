# UpdateStartedConfConfig

This API is used to modify meeting settings as the host, including whether to lock meeting sharing and participants who can join the meeting.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/mmc/control/conferences/updateStartedConfConfig`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Conference-Authorization
    required    string    header    Meeting control token, which is obtained through the API for [[obtaining a meeting control token](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0027.html)].
  --conferenceID
    required    string    query    Meeting ID.
  --allowOpenCamera
    optional    integer    body    participate open camera by self 0:forbid 1:allow
  --allowRename
    optional    integer    body    allow attendees to change their names 0:forbid 1:allow
  --allowUnmuteByOneself
    optional    integer    body    Allow yourself to unmute
    - 0: not allowed
    - 1: allowed
  --audienceCallInRestriction
    optional    integer    body    Webinar audience allowed to call in 0. all users 2.intra-enterprise users and invited users
  --callInRestriction
    optional    integer    body    Participants who can join the meeting.
    * 0: everyone.
    * 2: enterprise users.
    * 3: invited users.
  --chatPermission
    optional    integer    body    Conference chat permission 1. All participants are prohibited 2. Private chat only 3. Public chat only 4. Free chat
  --clientRecMode
    optional    integer    body    Local recording permission range on the client
    - 0: All
    - 1：All participants
    - 2：part participants
  --freeShare
    optional    integer    body    Grab sharing permission settings 0:chair/cohost can grab 1:all can grab
  --isLock
    optional    integer    body    lock conference 0：unlock 1：lock
  --lockSharing
    optional    integer    body    Whether to lock sharing.
    * 0: Do not lock the meeting.
    * 1: Lock the meeting.
```

## Examples

1. Run `hcloud Meeting UpdateStartedConfConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdateStartedConfConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "allowOpenCamera": 1,
    "allowRename": 1,
    "allowUnmuteByOneself": 1,
    "audienceCallInRestriction": 1,
    "callInRestriction": 1,
    "chatPermission": 1,
    "clientRecMode": 1,
    "freeShare": 1,
    "isLock": 1,
    "lockSharing": 1
  },
  "query": {
    "conferenceID": "value"
  }
}
```

```bash
hcloud Meeting UpdateStartedConfConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
