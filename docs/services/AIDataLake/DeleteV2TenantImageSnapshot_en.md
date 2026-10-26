# DeleteV2TenantImageSnapshot

Delete the specified image snapshot. Snapshots being created cannot be deleted. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `DELETE /v2/images/{{image_id}}/versions/{{version_id}}/image-snapshots/{{image_snapshot_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --image_id
    required    string    path    **Parameter Description**: Image ID. Can be obtained through[Query custom image list]Obtain the image ID (ListV2TenantImages.xml).
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --image_snapshot_id
    required    string    path    **Parameter Description**: Image snapshot ID. Can be obtained through[List Tenant Image Snapshots]Obtain image ID (ListV2TenantImageSnapshots.xml).
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --version_id
    required    string    path    **Parameter Description**: Image version ID. Can be obtained through[Query custom image version list]Obtain image version ID (ListV2TenantImageVersions.xml).
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake DeleteV2TenantImageSnapshot --cli-profile=profileName --image_id=value --image_snapshot_id=value --version_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
