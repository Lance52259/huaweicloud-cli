# SetProfileImage

This API is used to set the profile image of user

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/abs/profile-images`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --file
    required    file    formData    the binary image byte to upload, the size of an image file cannot exceed 10 MB and the size cannot exceed 4096 x 4096.
```

## Examples

1. Run `hcloud Meeting SetProfileImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SetProfileImage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "file": "path/to/file"
  }
}
```

```bash
hcloud Meeting SetProfileImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
