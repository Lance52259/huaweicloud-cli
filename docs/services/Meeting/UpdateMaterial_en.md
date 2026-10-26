# UpdateMaterial

This API is used to update a bulletin board material.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/sss/materials/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --id
    required    string    path    Material ID.
  --materialName
    optional    string    body    Material name.
```

## Examples

```bash
hcloud Meeting UpdateMaterial --cli-profile=profileName --X-Access-Token=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
