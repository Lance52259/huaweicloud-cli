# SwitchMode

This API is used by an administrator to switch the video display mode, including fixed participant broadcast and voice activation.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/mmc/control/conferences/display/mode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Conference-Authorization
    required    string    header    Meeting control token, which is obtained through the API for [[obtaining a meeting control token](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0027.html)].
  --conferenceID
    required    string    query    Meeting ID.
  --imageType
    required    integer    body    Layout type. The single-screen layout applies only to the voice activation mode.
    * 0: single-screen layout.
    * 1: continuous presence.
  --switchMode
    required    string    body    Video meeting display mode.
    * Fixed: The specified participant is displayed on the main screen.
    * VAS: voice activation. The participant who speaks most loudly is displayed on the main screen.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SwitchMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SwitchMode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "imageType": 1,
    "switchMode": "Fixed"
  },
  "query": {
    "conferenceID": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SwitchMode --cli-profile=profileName --cli-jsonInput=request.json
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
