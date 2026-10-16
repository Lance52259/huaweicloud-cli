# ShowWebTamperHostPolicy

This API is used to view web tamper protection policies.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/webtamper/{{host_id}}/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    Server ID. For this parameter to be valid, the server must have WTP enabled, or the WTP policy is not deleted after WTP is disabled.
    **Constraints**
    You need to use the ListWtpProtectHost API to query the WTP server protection status list. The **host_id** in the response body of the ListWtpProtectHost API is the server ID that meets the query conditions.
    **Range**
    Length**: 1 to 256 characters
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
```

## Examples

```bash
hcloud HSS ShowWebTamperHostPolicy --cli-profile=profileName --project_id=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  protect_dir_num
    integer    **Definition**
    Number of protected directories.
    **Range**
    Minimum value: **0**; maximum value: **50**.
  protect_dir_info.protect_dir_list.[N].protect_dir
    string    **Definition**
    Protected directory.
    **Range**
    Length: 0 to 512 characters
  protect_dir_info.protect_dir_list.[N].exclude_child_dir
    string    **Definition**
    Excluded subdirectory.
    **Range**
    Length: 0 to 512 characters
  protect_dir_info.protect_dir_list.[N].exclude_file_path
    string    **Definition**
    Excluded file path.
    **Range**
    Length: 0 to 512 characters
  protect_dir_info.protect_dir_list.[N].exclue_file_path
    string    **Definition**
    Excluded file path. This field has been deprecated. Use **exclude_file_path** instead.
    **Range**
    The value can contain 0 to 512 characters.
  protect_dir_info.protect_dir_list.[N].local_backup_dir
    string    **Definition**
    Local backup path. Only Linux servers are supported.
    **Range**
    Length**: 0 to 512 characters
  protect_dir_info.protect_dir_list.[N].protect_status
    string    **Definition**
    Protection status.
    **Range**
    - **closed**: disabled
    - **opened**: The protection is in progress.
    - **opening**: The function is being enabled.
    - **closing**: disabling
    - **open_failed**: Protection failed.
  protect_dir_info.protect_dir_list.[N].error
    string    **Definition**
    Failure cause. If protection status is **open_failed**, there is a failure cause.
    **Range**
    Length: 0 to 512 characters
  protect_dir_info.exclude_file_type
    string    **Definition**
    Excluded file types.
    **Range**
    Length: 0 to 512 characters
  protect_dir_info.protect_mode
    string    **Definition**
    Protection mode.
    **Range**
    - **recovery**: Interception mode
    - **alarm**: Alarm mode. Only Linux servers are supported.
  enable_timing_off
    boolean    **Definition**
    Scheduled protection switch status.
    **Range**
    - **True**: Scheduled protection is enabled.
    - **False**: Scheduled protection is not enabled.
  timing_off_config_info.week_off_list.[N]
    array<integer>    **Definition**
    Unprotected Days of a Week
    **Range**
    - **1**: Monday.
    - **2**: Tuesday.
    - **3**: Wednesday.
    - **4**: Thursday.
    - **5**: Friday.
    - **6**: Saturday.
    - **7**: Sunday.
  timing_off_config_info.timing_range_list.[N].time_range
    string    **Definition**
    Automatic unprotection period.
    **Range**
    Length: 0 to 512 characters
  timing_off_config_info.timing_range_list.[N].description
    string    **Definition**
    Description of the automatic unprotection period.
    **Range**
    Length: 0 to 512 characters
  enable_rasp_protect
    boolean    **Definition**
    Status of dynamic WTP. Only Linux servers are supported.
    **Range**
    - **True**: Dynamic WTP is enabled.
    - **False**: Dynamic WTP is not enabled.
  rasp_path
    string    **Definition**
    Tomcat bin directory for dynamic WTP.
    **Range**
    Length**: 0 to 512 characters
  enable_privileged_process
    boolean    **Definition**
    Privileged process status.
    **Range**
    - **True**: Privileged processes are enabled.
    - **False**: Privileged processes are not enabled.
  privileged_child_status
    boolean    **Definition**
    The trust status of the sub-processes of privileged processes. To configure this parameter, enable the privileged process first.
    **Range**
    - **True**: The sub-processes of privileged processes are trusted.
    - **False**: The sub-processes of privileged processes are not trusted.
  privileged_process_path_list.[N]
    array<string>    **Definition**
    Privileged process file path
    **Range**
    Length: 0 to 512 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable_privileged_process": true,
  "enable_rasp_protect": true,
  "enable_timing_off": true,
  "privileged_child_status": true,
  "privileged_process_path_list": [
    "/usr/bin/echo"
  ],
  "protect_dir_info": {
    "exclude_file_type": "log;pid;text",
    "protect_dir_list": [
      {
        "error": "The protected directory or backup directory was not found.",
        "local_backup_dir": "/root/test2",
        "protect_dir": "/root/test1",
        "protect_status": "open_failed"
      },
      {
        "error": "The protected directory or backup directory was not found.",
        "exclude_child_dir": "pro",
        "exclude_file_path": "path",
        "local_backup_dir": "/root/test4",
        "protect_dir": "/root/test3",
        "protect_status": "open_failed"
      }
    ],
    "protect_mode": "recovery"
  },
  "protect_dir_num": 1,
  "rasp_path": "/usr/bin/tomcat/bin",
  "timing_off_config_info": {
    "timing_range_list": [
      {
        "description": "close",
        "time_range": "02:00-04:00"
      },
      {
        "time_range": "12:05-14:00"
      }
    ],
    "week_off_list": [
      1,
      2,
      4,
      6
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
