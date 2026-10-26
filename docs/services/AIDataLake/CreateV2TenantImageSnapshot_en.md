# CreateV2TenantImageSnapshot

Create a snapshot for the specified image version. This API is asynchronous. A maximum of one snapshot can be created per image version. After creation, the status is Creating, can be queried through[List Tenant Image Snapshots](ListV2TenantImageSnapshots.xml) to get the image snapshot creation result.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/images/{{image_id}}/versions/{{version_id}}/image-snapshots`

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
  --version_id
    required    string    path    **Parameter Description**: Image version ID. Can be obtained through[Query custom image version list]Obtain image version ID (ListV2TenantImageVersions.xml).
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --name
    required    string    body    **Parameter Description**: Snapshot name (user-specified, used to identify snapshot purpose).
    **Constraints**: N/A.
    **Value Range**: String of 1-190 characters starting with a lowercase letter, consisting of lowercase letters, numbers, and hyphens (-), ending with a lowercase letter or number.
    **Default Value**: N/A.
  --image_snapshot_size
    optional    integer    body    **Parameter Description**: Snapshot size, in GiB. If not passed, automatically estimated at 3x the image size.
    **Constraints**: N/A.
    **Value Range**: 20~400。
    **Default Value**: N/A.
  --reserved_days
    optional    integer    body    **Parameter Description**: Image validity days, 0 means never expires.
    **Constraints**: N/A.
    **Value Range**: 0-65536 days.
    **Default Value**: 0。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake CreateV2TenantImageSnapshot --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake CreateV2TenantImageSnapshot --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image_snapshot_size": 1,
    "name": "value",
    "reserved_days": 1
  },
  "path": {
    "image_id": "value",
    "version_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake CreateV2TenantImageSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
