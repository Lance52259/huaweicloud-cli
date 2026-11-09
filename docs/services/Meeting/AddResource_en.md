# AddResource

This API is used to allocate new enterprise resources. This API can also be used to modify allocated enterprise resources. If resourceId is carried in the request, Huawei Cloud Meeting Management Platform determines whether the resource exists. If the resource exists, Huawei Cloud Meeting Management Platform modifies the resource. (For details about parameters that can be modified, see the API for modifying enterprise resources.) Otherwise, Huawei Cloud Meeting Management Platform adds the resource.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/dcs/sp/corp/{{corp_id}}/resource`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting AddResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting AddResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "count": 10,
    "expireDate": 2549030400000,
    "id": "ff108081699b36cd0119c411a0980153",
    "type": "VMR",
    "typeId": "ff808081699b56cb0169c411a0980152"
  },
  "path": {
    "corp_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting AddResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
