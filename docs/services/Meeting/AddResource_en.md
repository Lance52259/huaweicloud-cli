# AddResource

This API is used to allocate new enterprise resources. This API can also be used to modify allocated enterprise resources. If resourceId is carried in the request, Huawei Cloud Meeting Management Platform determines whether the resource exists. If the resource exists, Huawei Cloud Meeting Management Platform modifies the resource. (For details about parameters that can be modified, see the API for modifying enterprise resources.) Otherwise, Huawei Cloud Meeting Management Platform adds the resource.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/dcs/sp/corp/{{corp_id}}/resource`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --corp_id
    required    string    path    Enterprise ID.
  --[N].count
    optional    integer    body    Resource quantity.
  --[N].expireDate
    optional    integer    body    UTC time when the resource expires.
  --[N].id
    optional    string    body    Resource ID. If this parameter is not passed, the value is automatically generated.
  --[N].type
    optional    string    body    Resource type.
    - VMR        - cloud meeting room.
    - CONF_CALL  - concurrent participant.
    - HARD_1080P - 1080p hard terminal access account.
    - HARD_720P  - 720p hard terminal access account.
    - SOFT       - user account.
    - ROOM       - whiteboard account.
    - LIVE       - live broadcast port.
    - RECORD     - recording storage space.
    - HARD_THIRD_PARTY - third-party hard terminal access account.
    - HUAWEI_VISION - smart TV account.
    - IDEA_HUB   - ideahub
  --[N].typeId
    optional    string    body    Resource type ID. For example, cloud meeting rooms can be divided into 5-participant and 10-participant cloud meeting rooms. In this case, the resource type is cloud meeting room, and typeId is vmrPkgId. vmrPkgId is used to distinguish the following resource subtypes:
    - vmr10:ff808081699b56d40169c410d5080179
    - vmr50:ff808081699b56cb0169c411a0980152
    - vmr100:ff808081699b56cb0169c41167850151
    - vmr200:ff808081699b56d40169c410913d0178
    - vmr25:ff808081699b56d40169c4111fe5017a
    - vmr300:ff8080816b9ec3ab016bdff237962e83
    - vmr400:ff8080816b9ec475016bdff37efc279f
    - vmr500:ff8080816b9ec3ab016bdff338542e84
```

## Examples

1. Run `hcloud Meeting AddResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting AddResource --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "count": 1,
    "expireDate": 1,
    "id": "value",
    "type": "value",
    "typeId": "value"
  },
  "path": {
    "corp_id": "value"
  }
}
```

```bash
hcloud Meeting AddResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
