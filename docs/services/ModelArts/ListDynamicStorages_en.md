# ListDynamicStorages

This API is used to obtain the list of dynamic storage volumes mounted to a specified notebook instance.
It is used when you need to obtain the storage ID, storage type, mounting path, and mounting status of the dynamic storage mounted to a specified notebook instance. If the mounting fails, an error message is returned.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/notebooks/{{instance_id}}/storage`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**: Notebook instance ID. The ID is in the format of a Universally Unique Identifier (UUID). For details about how to obtain the ID, see [[Querying Notebook Instances](https://support.huaweicloud.com/intl/en-us/api-modelarts/ListNotebooks.html#section0)](tag:hk).
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ListDynamicStorages --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  current
    integer    **Definition**: Current page number.
    **Range**: Positive integers
  data.[N].category
    string    **Definition**: Storage type. The value can be **OBS**, **OBSFS**, or **EFS**.
    **Range**: N/A
  data.[N].id
    string    **Definition**: ID of the dynamically mounted instance.
    **Range**: N/A
  data.[N].mount_path
    string    **Definition**: Path mounted to the notebook instance.
    **Range**: N/A
  data.[N].status
    string    **Definition**: Dynamic mounting status.
    **Range**
    - **MOUNTING**: being mounted
    - **MOUNT_FAILED**: mounting failed
    - **MOUNTED**: mounted
    - **UNMOUNTING**: being unmounted
    - **UNMOUNT_FAILED**: unmounting failed
    - **UNMOUNTED**: unmounted
  data.[N].uri
    string    **Definition**: Storage path.
    **Range**: N/A
  data.[N].failure_reason
    string    **Definition**: Mounting failure cause. This parameter is returned when the dynamic mounting status is **MOUNT_FAILED**.
    **Range**: N/A
  data.[N].efs_id
    string    **Definition**: EFS storage instance ID.
    **Range**: N/A
  data.[N].mount_type
    string    **Definition**: Storage mount type.
    **Range**: The value can be:
    
    - **STATIC**: Storage cannot be mounted or unmounted when the instance is running.
    - **DYNAMIC**: Storage can be mounted and unmounted when the instance is running.
  pages
    integer    **Definition**: Total number of pages.
    **Range**: Positive integers
  size
    integer    **Definition**: Number of records on each page
    **Range**: Positive integers
  total
    integer    **Definition**: Total number of records.
    **Range**: Non-negative integers
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": 1,
  "data": [
    {
      "category": "OBSFS",
      "id": "91dd2d3f-2d92-475f-a375-04636af26cc9",
      "mount_path": "/data/mnt/obsfs/",
      "status": "MOUNTED",
      "uri": "obs://bucket-name/dir/to/mount/"
    },
    {
      "category": "EFS",
      "failure_reason": "Connection timed out, exit status 32",
      "id": "16d45f01-36c4-43ad-b686-630ae2141665",
      "mount_path": "/data/mnt/efs/",
      "status": "MOUNT_FAILED",
      "uri": "efa18c35-72f1-48a3-b2f7-7615da361f1a.sfsturbo.internal:/dir/to/mount/"
    }
  ],
  "pages": 1,
  "size": 2,
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
