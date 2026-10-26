# GlanceDeleteImage

This API is used to delete a private image. You can only delete your own private images.

- Service: IMS (IMS)
- API Version: v2
- Request: `DELETE /v2/images/{{image_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --image_id
    required    string    path    Specifies the image ID.
  --delete_backup
    optional    boolean    body    Specifies whether to delete the CSBS backups or CBR backups associated with a full-ECS image when the image is deleted. The value can be true or false.
    true: When a full-ECS image is deleted, its CSBS backups or CBR backups are also deleted.
    false: When a full-ECS image is deleted, its CSBS backups or CBR backups are not deleted.
```

## Examples

```bash
hcloud IMS GlanceDeleteImage --cli-profile=profileName --image_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
