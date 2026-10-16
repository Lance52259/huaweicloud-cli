# BatchStartWebTamperProtection

This API is used to enable web tamper protection for servers in batches.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/webtamper/protection/batch-open`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --host_id_list.[N]
    required    array<string>    body    **Definition**
    ID of the server where protection is to be enabled. You can only enter the ID of the server where web tamper protection has not been enabled.
    **Constraints** 
    You can only enter the ID of the server where web tamper protection has not been enabled.
    **Range**
    Length: 0 to 128 characters
    **Default Value** 
    N/A
  --protect_dir_info.protect_dir_list.[N].protect_dir
    required    string    body    **Definition**
    Protected directory.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters For Linux servers, the value must start with a slash (/) and cannot end with a slash (/). Only letters, numbers, underscores (_), hyphens (-), and periods (.) are allowed. For Windows servers, the directory name cannot start with a space or end with a backslash (\), and cannot contain the following special characters: ;/*?"<>|
    **Default Value**
    N/A
  --charging_mode
    optional    string    body    **Definition**
    Billing mode.
    **Constraints**
    N/A
    **Range**
    - **packet_cycle**: Yearly/monthly. You can specify **resource_id**.
    - **on_demand**: Pay-per-use. You do not need to specify **resource_id**.
    
    **Default Value**
    on_demand
  --enable_privileged_process
    optional    boolean    body    **Definition**
    Privileged process status.
    **Constraints**
    N/A
    **Range**
    - **True**: Privileged processes are enabled. **privileged_process_info** must be set.
    - **False**: Privileged processes are disabled. **privileged_process_info** does not need to be set.
    
    **Default Value**
    False
  --enable_rasp_protect
    optional    boolean    body    **Definition**
    Whether to enable dynamic web tamper protection. This parameter is supported only for Linux servers.
    **Constraints**
    Dynamic web tamper protection can be enabled only for Linux servers. This parameter cannot be set for Windows servers.
    **Range**
    - **True**: Dynamic web tamper protection is enabled. **rasp_path** must be set.
    - **False**: Dynamic web tamper protection is disabled. **rasp_path** does not need to be set.
    
    **Default Value**
    False
  --enable_timing_off
    optional    boolean    body    **Definition**
    Scheduled protection switch status.
    **Constraints**
    N/A
    **Range**
    - **True**: Enable scheduled unprotection. **timing_off_config_info** must be specified.
    - **False**: Disable scheduled unprotection. **timing_off_config_info** does not need to be specified.
    
    **Default Value**
    False
  --privileged_process_info.privileged_child_status
    optional    boolean    body    **Definition**
    Trustworthy status of a privileged process and its subprocesses.
    **Constraints** 
    N/A
    **Range**
    - **True**: The sub-processes of privileged processes are trusted.
    - **False**: The sub-processes of privileged processes are not trusted.
    
    **Default Value** 
    False
  --privileged_process_info.privileged_process_path_list.[N]
    optional    array<string>    body    **Definition**
    Privileged process file path
    **Constraints** 
    N/A
    **Range**
    Length: 0 to 512 characters
    **Default Value** 
    N/A
  --protect_dir_info.exclude_file_type
    optional    string    body    **Definition**
    Excluded file types.
    **Constraints**
    N/A
    **Range**
    The file type can contain only letters and numbers. A maximum of 10 file types can be added. Each file type can contain a maximum of 10 characters. Multiple file types are separated by semicolons (;).
    **Default Value**
    N/A
  --protect_dir_info.protect_dir_list.[N].exclude_child_dir
    optional    string    body    **Definition**
    Excluded subdirectory.
    **Constraints**
    N/A
    **Range**
    A subdirectory must be a relative path under the protected directory. A subdirectory can be up to 256 characters long. Up to 10 subdirectories are allowed. Use semicolons (;) to separate them. A subdirectory name on a Linux server cannot start or end with a slash (/). A subdirectory name on a Windows server cannot start or end with a backslash (\).
    **Default Value**
    N/A
  --protect_dir_info.protect_dir_list.[N].exclude_file_path
    optional    string    body    **Definition**
    Excluded file path.
    **Constraints**
    An excluded file path can only be set for Linux servers.
    **Range**
    An excluded file path must be a relative path under the protected directory. It can be up to 256 characters long, and cannot start or end with a slash (/). Up to 50 paths are allowed. Use semicolons (;) to separate them.
    **Default Value**
    N/A
  --protect_dir_info.protect_dir_list.[N].local_backup_dir
    optional    string    body    **Definition**
    A local backup path is required for Linux servers.
    **Constraints**
    A local backup path can only be set for Linux servers.
    **Range**
    A local backup path cannot contain semicolons (;), start with a space, or end with a slash (/). Up to 256 characters are allowed.
    **Default Value**
    N/A
  --protect_dir_info.protect_mode
    optional    string    body    **Definition**
    Protection mode. Only Linux servers support the alarm mode. Windows servers only support the interception mode.
    **Constraints**
    N/A
    **Range**
    - **recovery**: Interception mode
    - **alarm**: Alarm mode. Only Linux servers are supported.
    
    **Default Value**
    recovery
  --rasp_path
    optional    string    body    **Definition**
    Tomcat bin directory of dynamic WTP. This parameter is supported only for Linux servers.
    **Constraints**
    The Tomcat bin directory of dynamic WTP can be configured only for Linux servers. This parameter cannot be set for Windows servers.
    **Range**
    Length: 1 to 256 characters. The value must start with a slash (/) and cannot end with a slash (/). Only letters, numbers, underscores (_), hyphens (-), and periods (.) are allowed.
    **Default Value**
    N/A
  --resource_id
    optional    string    body    **Definition**
    Resource ID, that is, the WTP quota ID. This parameter can be specified when **charging_mode** is set to **packet_cycle**. You can also leave this parameter blank, indicating that a quota is randomly selected.
    **Constraints** 
    N/A
    **Range**
    Length: 0 to 64 characters
    **Default Value** 
    N/A
  --tags.[N].key
    optional    string    body    **Definition**
    Key.
    **Range**
    Each tag key can contain a maximum of 128 Unicode characters. The **key** cannot be left blank.
  --tags.[N].value
    optional    string    body    **Definition**
    Value.
    **Range**
    Each tag value can contain a maximum of 255 Unicode characters.
  --timing_off_config_info.timing_range_list.[N].description
    optional    string    body    **Definition**
    Description of the automatic unprotection period.
    **Constraints**
    N/A
    **Range**
    Length**: 0 to 20 characters
    **Default Value**
    N/A
  --timing_off_config_info.timing_range_list.[N].time_range
    optional    string    body    **Definition**
    Time range during which protection is automatically disabled. The start time and end time are separated by a hyphen (-), for example, 15:00-15:30.
    **Constraints**
    A time range must be at least 5 minutes. Time ranges (except for those starting at 00:00 or ending at 23:59) cannot overlap and must have at least a 5-minute interval.
    **Range**
    Length: 0 to 20 characters
    **Default Value**
    N/A
  --timing_off_config_info.week_off_list.[N]
    optional    array<integer>    body    **Definition**
    Unprotected days of a week.
    **Constraints**
    N/A
    **Range**
    - **1**: Monday
    - **2**: Tuesday
    - **3**: Wednesday
    - **4**: Thursday
    - **5**: Friday
    - **6**: Saturday
    - **7**: Sunday
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS BatchStartWebTamperProtection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS BatchStartWebTamperProtection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "charging_mode": "value",
    "enable_privileged_process": true,
    "enable_rasp_protect": true,
    "enable_timing_off": true,
    "host_id_list": [
      {}
    ],
    "privileged_process_info": {
      "privileged_child_status": true,
      "privileged_process_path_list": [
        {}
      ]
    },
    "protect_dir_info": {
      "exclude_file_type": "value",
      "protect_dir_list": [
        {
          "exclude_child_dir": "value",
          "exclude_file_path": "value",
          "local_backup_dir": "value",
          "protect_dir": "value"
        }
      ],
      "protect_mode": "value"
    },
    "rasp_path": "value",
    "resource_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "timing_off_config_info": {
      "timing_range_list": [
        {
          "description": "value",
          "time_range": "value"
        }
      ],
      "week_off_list": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS BatchStartWebTamperProtection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
