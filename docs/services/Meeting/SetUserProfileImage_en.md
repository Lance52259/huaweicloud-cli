# SetUserProfileImage

Set profile image for users in an enterprise. (Only the enterprise administrator can invoke this API)

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/abs/profile-images/{{user_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --user_id
    required    string    path    userId of the enterprise user who sets the profile image.
  --file
    required    file    formData    the binary image byte to upload, the size of an image file cannot exceed 10 MB and the size cannot exceed 4096 x 4096.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SetUserProfileImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SetUserProfileImage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SetUserProfileImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
