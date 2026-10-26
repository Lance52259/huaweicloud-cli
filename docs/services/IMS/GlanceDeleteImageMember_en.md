# GlanceDeleteImageMember

This API is used to stop image sharing by deleting the tenant with whom the image is shared.

- Service: IMS (IMS)
- API Version: v2
- Request: `DELETE /v2/images/{{image_id}}/members/{{member_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --image_id
    required    string    path    Specifies the image ID.
  --member_id
    required    string    path    Specifies the member ID.
```

## Examples

```bash
hcloud IMS GlanceDeleteImageMember --cli-profile=profileName --image_id=value --member_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
