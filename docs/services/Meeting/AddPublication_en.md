# AddPublication

This API is used to add a bulletin board publication.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/sss/publications`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --deptList.[N]
    required    array<string>    body    List of codes of departments that a publication is published to.
  --deviceList.[N]
    required    array<string>    body    List of IDs of devices that the publication is published to.
  --endTime
    required    integer    body    End time.
  --publishName
    required    string    body    Publication name.
  --startTime
    required    integer    body    Start time.
  --programList.[N]
    optional    array<string>    body    List of IDs of programs to publish.
```

## Examples

1. Run `hcloud Meeting AddPublication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting AddPublication --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "deptList": [
      {}
    ],
    "deviceList": [
      {}
    ],
    "endTime": 1,
    "programList": [
      {}
    ],
    "publishName": "value",
    "startTime": 1
  }
}
```

```bash
hcloud Meeting AddPublication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
