# AddMaterial

This API is used to add a bulletin board material.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/sss/materials`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --file
    required    file    formData    Material file.
    * Only JPG, JPEG, and PNG files can be uploaded. The resolution ratio is 16:9. The maximum resolution is 3840 x 2160 pixels (recommended).
    * Name the image before uploading it.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting AddMaterial --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting AddMaterial --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "file": "path/to/file"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting AddMaterial --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
