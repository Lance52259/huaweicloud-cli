# DeleteImageGroup

The API for deleting an image group is used to delete all version objects in the image group. For a private image, you can delete the SWR image content by setting parameters. This API is applicable to the following scenarios: When an image is no longer needed, is incorrectly configured, or resources need to be cleared, you can use this API to delete all versions in a specified image group. The prerequisite for using this interface is that the mirroring group exists and the user has the permission to delete the mirroring group. After the deletion is complete, all version objects in the mirror group are permanently removed, and related resources and configurations are cleared. If the mirror group does not exist, the user does not have the permission to perform operations, or the mirror is being used, the interface returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/images/group/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Parameter Description**: Image group ID. The ID format is a universally unique identifier (Universally Unique Identifier, UUID for short).
    **Constraints and Limitations**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --is_force
    optional    boolean    body    Whether to delete the associated SWR image. The default value is false.
    
    **Definition**: Whether to delete the associated SWR image. 
    **Constraints**: true or false。 
    **Range**: true or false. 
    **Default Value**: false。
```

## Examples

```bash
hcloud ModelArts DeleteImageGroup --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    **Definition**: Image name.
    **Range**: N/A
  create_at
    integer    **Definition**: UTC time when the image is created, accurate to millisecond.
    **Range**: N/A
  namespace
    string    **Definition**: SWR organization to which the image belongs.
    **Range**: N/A
  update_at
    integer    **Definition**: Time (UTC) when the image was last updated, accurate to millisecond.
    **Range**: N/A
  version_count
    integer    **Definition**: Number of image versions.
    **Range**: N/A
  description
    string    **Definition**: Image description.
    **Range**: N/A
  read_me
    string    **Definition**: Image guide.
    **Range**: N/A
  icon_name
    string    **Definition**: Image icon name.
    **Range**: N/A
  id
    string    **Definition**: Image id.
    **Range**: N/A
  swr_instance_name
    string    **Definition**: Image repository name of the SWR enterprise edition.
    **Range**: N/A
  swr_instance_id
    string    **Definition**: Image repository ID of the SWR enterprise edition.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_at": 1773668206040,
  "description": "custome_image",
  "icon_name": "Docker",
  "id": "0679184a-c22a-4326-b94d-011224ada4a4",
  "name": "pytorch",
  "namespace": "image_dev",
  "read_me": "### Redme \n\n",
  "update_at": 1773668206040,
  "version_count": 1
}
```
### Successful response example (HTTP 204)

```json
{}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
