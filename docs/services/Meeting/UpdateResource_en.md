# UpdateResource

This API is used to modify the expiration time and suspension status of enterprise resources.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/dcs/sp/corp/{{corp_id}}/resource`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting UpdateResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdateResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "expireDate": 2549030400000,
    "id": "733ff391f2a14360af3b93bd1325f9f9",
    "isDisabled": true,
    "type": "VMR"
  },
  "path": {
    "corp_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting UpdateResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
