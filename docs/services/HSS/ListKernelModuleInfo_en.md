# ListKernelModuleInfo

This API is used to query the kernel module information of a server.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/{{host_id}}/kernel-module`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --name
    optional    string    query    **Definition**
    Kernel module name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    
    **Default Value**
    N/A
```

## Examples

```bash
hcloud HSS ListKernelModuleInfo --cli-profile=profileName --project_id=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].name
    string    **Definition**
    Kernel module name.
    **Range**
    Length: 0 to 256 characters
  data_list.[N].file_name
    string    **Definition**
    File name.
    **Range**
    Length: 0 to 256 characters
  data_list.[N].version
    string    **Definition**
    Kernel module version
    **Range**
    Length: 0 to 64 characters
  data_list.[N].srcversion
    string    **Definition**
    Source Code Version
    **Range**
    Length: 0 to 64 characters
  data_list.[N].path
    string    **Definition**
    File path
    **Range**
    Length: 0 to 1024 characters
  data_list.[N].size
    integer    **Definition**
    File size
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].mode
    string    **Definition**
    File permissions
    **Range**
    Length: 0 to 32 characters
  data_list.[N].uid
    integer    **Definition**
    File UID
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].ctime
    integer    **Definition**
    File creation time.
    **Range**
    Minimum value: 0; maximum value: 2^63-1
  data_list.[N].mtime
    integer    **Definition**
    Last Modified At
    **Range**
    Minimum value: 0; maximum value: 2^63-1
  data_list.[N].hash
    string    **Definition**
    File hash.
    **Range**
    Length: 0 to 64 characters
  data_list.[N].desc
    string    **Definition**
    Description of the kernel module
    **Range**
    Length: 0 to 256 characters
  data_list.[N].record_time
    integer    **Definition**
    Scanned On
    **Range**
    Minimum value: 0; maximum value: 2^63-1
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "ctime": 1722251563,
      "desc": "low-level driver for generic ATA",
      "file_name": "ata_generic.ko.xz",
      "hash": "f7192af88bf211e1c5b981a10e6c0a6b612163da6f336fd1d7cee95109a42e7c",
      "mode": "-rw-r--r--",
      "mtime": 1720817879,
      "name": "ata_generic",
      "path": "/lib/modules/5.14.0-480.el9.x86_64/kernel/drivers/ata/ata_generic.ko.xz",
      "record_time": 1758187585087,
      "size": 7432,
      "srcversion": "31299D553C1274E39FAADC4",
      "uid": 0,
      "version": "0.2.15"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
