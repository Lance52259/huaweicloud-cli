# DetachDynamicStorage

This API is used to dynamically unmount a dynamic storage instance from a running notebook instance.

It is used when you need to clear or reorganize the mounted resources of a notebook instance. You can use this API to unmount a specified storage instance. Before using this API, ensure that you have logged in to the system and have the permission to access the target notebook instance. The notebook instance must be running and the storage instance must be in the **MOUNTED**, **UNMOUNT_FAILED**, or **MOUNT_FAILED** state. After this API is called, the system unmounts the specified storage instance. The notebook container cannot perform operations on the files or objects in the storage, which remain unchanged. If you do not have the permission to access the specified instance or the notebook instance is not running, an error message is returned.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/notebooks/{{instance_id}}/storage/{{storage_id}}`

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
  --storage_id
    required    string    path    **Definition**: Storage ID. The ID is in UUID format.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts DetachDynamicStorage --cli-profile=profileName --project_id=value --instance_id=value --storage_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  category
    string    **Definition**: Storage type. The value can be **OBS**, **OBSFS**, or **EFS**.
    **Range**: N/A
  id
    string    **Definition**: ID of the dynamically mounted instance.
    **Range**: N/A
  mount_path
    string    **Definition**: Path mounted to the notebook instance.
    **Range**: N/A
  status
    string    **Definition**: Dynamic mounting status.
    **Range**
    - **MOUNTING**: being mounted
    - **MOUNT_FAILED**: mounting failed
    - **MOUNTED**: mounted
    - **UNMOUNTING**: being unmounted
    - **UNMOUNT_FAILED**: unmounting failed
    - **UNMOUNTED**: unmounted
  uri
    string    **Definition**: Storage path.
    **Range**: N/A
  failure_reason
    string    **Definition**: Mounting failure cause. This parameter is returned when the dynamic mounting status is **MOUNT_FAILED**.
    **Range**: N/A
  efs_id
    string    **Definition**: EFS storage instance ID.
    **Range**: N/A
  mount_type
    string    **Definition**: Storage mount type.
    **Range**: The value can be:
    
    - **STATIC**: Storage cannot be mounted or unmounted when the instance is running.
    - **DYNAMIC**: Storage can be mounted and unmounted when the instance is running.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category": "OBSFS",
  "id": "91dd2d3f-2d92-475f-a375-04636af26cc9",
  "mount_path": "/data/mnt/pfs/",
  "status": "UNMOUNTING",
  "uri": "obs://pfs-name/dir/to/mount/"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
