# AttachDynamicStorage

This API allows you to mount dynamic storage to a specified directory of a running notebook instance. After this API is called, the system mounts the specified storage instance to the notebook instance in **asynchronous** mode. After the mounting is complete, you can read and write files of the storage instance in the container. If you do not have the permission to access the specified notebook instance or the notebook instance is not running, the API will return an error message.

Supported storage types:
- **OBS**: Select this when OBS buckets are used directly as persistent storage for AI development and exploration. However, frequent read and write performance of small files is poor. **Do not use this in model training and large file decompression scenarios. Otherwise, the system may lag when you perform operations on notebook files**.
- **PFS**: This high-performance object storage system offers cost-effective storage and fast high throughput. It efficiently handles high-performance computing (HPC) tasks but struggles with frequent small-file reads and writes. The system may lag when you perform operations on notebook files.
- **SFS Turbo**: Only dedicated resource pool instances can be mounted. **Before mounting, you need to associate the network on the resource pool network management page**. It can be used in multiple environments and can be shared among multiple development and training environments. It works well for exploratory tasks and experiments but struggles with heavy I/O operations.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/notebooks/{{instance_id}}/storage`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**: Notebook instance ID. The ID is in the format of a Universally Unique Identifier (UUID). For details about how to obtain the ID, see [[Querying Notebook Instances](https://support.huaweicloud.com/intl/en-us/api-modelarts/ListNotebooks.html#section0)](tag:hk).
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --category
    required    string    body    **Definition**: Storage type for dynamic mounting.
    **Constraints**: N/A
    **Range**
    - **OBS**
    - **OBSFS**: parallel file system (PFS)
    - **EFS**: SFS Turbo
    
    **Default Value**: None
  --mount_path
    required    string    body    **Definition**: Path mounted to the notebook instance.
    **Constraints**: The value must be a subdirectory of the **/data** directory.
    **Range**: The value can contain at most 256 characters and must be in the **/data/** subdirectory of the notebook instance.
    **Default Value**: None
  --uri
    required    string    body    **Definition**: Storage path, for example, **obs://modelarts/notebook/** or **da669f6e-5591-4c10-b2a7-18d053a75677.sfsturbo.internal:/notebook**.
    **Constraints**: The value must be a valid mount path in PFS or SFS Turbo.
    **Range**: The value can contain at most 256 characters.
    **Default Value**: N/A
  --efs_id
    optional    string    body    **Definition**: SFS Turbo instance ID.
    **Constraints**: This parameter is mandatory if **category** is set to **EFS**.
    **Value Range**: The value is a valid UUID.
    **Default Value**: None
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts AttachDynamicStorage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts AttachDynamicStorage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "OBSFS",
    "efs_id": "string",
    "mount_path": "dynamic mount path in notebook, must in sub dir of /data/",
    "uri": "obs://modelarts/notebook/"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts AttachDynamicStorage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "status": "MOUNTING",
  "uri": "obs://pfs-name/dir/to/mount/"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
