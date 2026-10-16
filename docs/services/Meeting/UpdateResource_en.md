# UpdateResource

This API is used to modify the expiration time and suspension status of enterprise resources.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/dcs/sp/corp/{{corp_id}}/resource`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --corp_id
    required    string    path    Enterprise ID.
  --[N].expireDate
    optional    integer    body    Time when a resource expires.
  --[N].id
    optional    string    body    Resource ID.
  --[N].isDisabled
    optional    boolean    body    Whether the resource is disabled.
  --[N].type
    optional    string    body    Resource type. id and type uniquely identify an enterprise resource. If only the resource ID is specified, multiple resources may be modified.
    - VMR: cloud meeting room.
    - CONF_CALL: concurrent participant.
    - HARD_1080P: 1080p hard terminal access account.
    - HARD_720P: 720p hard terminal access account.
    - SOFT: user account.
    - ROOM: whiteboard account.
    - LIVE: live broadcast port.
    - RECORD: recording storage space.
    - HARD_THIRD_PARTY: third-party hard terminal access account.
    - HUAWEI_VISION: smart TV account.
```

## Examples

1. Run `hcloud Meeting UpdateResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdateResource --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "expireDate": 1,
    "id": "value",
    "isDisabled": true,
    "type": "value"
  },
  "path": {
    "corp_id": "value"
  }
}
```

```bash
hcloud Meeting UpdateResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
