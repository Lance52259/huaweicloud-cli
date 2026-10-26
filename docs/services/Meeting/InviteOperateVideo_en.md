# InviteOperateVideo

This API is used to invite a participant to enable or disable the camera as the host.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/mmc/control/conferences/participants/video`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Conference-Authorization
    required    string    header    Meeting control token, which is obtained through the API for [[obtaining a meeting control token](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0027.html)].
  --conferenceID
    required    string    query    Meeting ID.
  --participantID
    required    string    query    Participant ID, which can be obtained through the API for querying a participant ID.
  --status
    required    integer    body    Whether to invite a participant to enable the camera or invite a participant to disable the camera.
    0: Invite a participant to enable the camera.
    1: Invite a participant to disable the camera.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting InviteOperateVideo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting InviteOperateVideo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "status": 1
  },
  "query": {
    "conferenceID": "value",
    "participantID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting InviteOperateVideo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 403)

```json
{
  "error_code": "MMC.111072117",
  "error_msg": "CONF_NOT_SUPPORT_INVITE_OPEN_VIDEO"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
