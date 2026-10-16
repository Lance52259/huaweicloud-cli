# DeleteVisionActiveCode

This API is used by an enterprise administrator to delete activation codes.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `DELETE /v1/usg/dcs/corp/vision/activecode`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --[N]
    optional    array<string>    body    -
```

## Examples

1. Run `hcloud Meeting DeleteVisionActiveCode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting DeleteVisionActiveCode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json

```

```bash
hcloud Meeting DeleteVisionActiveCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
