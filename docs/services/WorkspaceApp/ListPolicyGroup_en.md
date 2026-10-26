# ListPolicyGroup

Queries the brief information of a policy group, including the application object and policy items.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/policy-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records to be queried. Range: 1 to 100.
  --offset
    optional    integer    query    Query offset
  --policy_group_name
    optional    string    query    Filters results by policy group name.
  --policy_group_type
    optional    integer    query    Filters results by policy group type name. **0**: VM; **4**: policy template.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListPolicyGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListPolicyGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "policy_group_name": "value",
    "policy_group_type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  total_count
    integer    Total number of policies.
  items.[N].id
    string    Unique policy group ID
  items.[N].name
    string    Policy group name
  items.[N].priority
    integer    Priority
  items.[N].description
    string    Server group description
  items.[N].targets.[N].target_id
    string    Object ID
  items.[N].targets.[N].target_name
    string    Object name
  items.[N].targets.[N].target_type
    string    Object type. Options:
    **USER**: user
    **target_id**: user ID
    **target_name**: username
    **USERGROUP**: user group
    **target_id**: user group ID
    **target_name**: user group name
    **APP_GROUP**: application group
    **target_id**: application group ID
    **target_name**: application group name
    **OU**: organization unit
    **target_id**: OU ID
    **target_name**: OU name
    **ALL**
    **target_id**: default-apply-all-targets
    **target_name**: All-Targets
  items.[N].policies.peripherals.usb_port_redirection.usb_enable
    boolean    Indicates whether to enable USB port redirection. Options:
    - **false**: no
    **true**: yes
  items.[N].policies.peripherals.usb_port_redirection.options.usb_image_enable
    boolean    Indicates whether to enable image devices, such as a scanner. Options:
    - **false**: no;
    - **true**: yes.
  items.[N].policies.peripherals.usb_port_redirection.options.usb_video_enable
    boolean    Indicates whether to enable video devices, such as cameras. Options:
    - **false**: no;
    - **true**: yes.
  items.[N].policies.peripherals.usb_port_redirection.options.usb_printer_enable
    boolean    Indicates whether to enable print devices, such as a printer. Options:
    - **false**: no;
    - **true**: yes.
  items.[N].policies.peripherals.usb_port_redirection.options.usb_storage_enable
    boolean    Indicates whether to enable storage devices, such as USB flash drives. Options:
    - **false**: no;
    - **true**: yes.
  items.[N].policies.peripherals.usb_port_redirection.options.wireless_devices_enable
    boolean    Indicates whether to enable wireless connections, such as Bluetooth. Options:
    - **false**: no;
    - **true**: yes.
  items.[N].policies.peripherals.usb_port_redirection.options.network_devices_enable
    boolean    Indicates whether to enable network devices, such as a wireless NIC. Options:
    - **false**: no;
    - **true**: yes.
  items.[N].policies.peripherals.usb_port_redirection.options.usb_smart_card_enable
    boolean    Indicates whether to enable smartcard devices, such as USB keys. Options:
    - **false**: no;
    - **true**: yes.
  items.[N].policies.peripherals.usb_port_redirection.options.other_usb_devices_enable
    boolean    Indicates whether to enable the redirection of other USB devices. Options:
    - **false**: no;
    - **true**: yes.
  items.[N].policies.peripherals.usb_port_redirection.options.usb_redirection_customization_policy
    string    Customized USB port redirection policy
  items.[N].policies.peripherals.usb_port_redirection.options.usb_redirection_mode
    string    USB redirection mode. Options:
    - **Classical mode**
    - **Common mode**
  items.[N].policies.peripherals.device_redirection.printer_redirection.printer_enable
    boolean    Specifies whether to enable printer redirection. Options:
    - **false**: no;
    **true**: yes;
  items.[N].policies.peripherals.device_redirection.printer_redirection.options.sync_client_default_printer_enable
    boolean    Specifies whether to enable the synchronization of the default client printer. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.peripherals.device_redirection.printer_redirection.options.universal_printer_driver
    string    Universal printer driver. Options:- **Default**: Universal Printing for Linux- **PS**: HDP XPSDrv Driver for windows- **HDP XPSDrv Driver**- **Universal Printing PCL 5**- **Universal Printing PCL 6**- **Universal Printing PS**
  items.[N].policies.peripherals.device_redirection.session_printer.session_printer_enable
    boolean    Indicates whether to enable session printer. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.peripherals.device_redirection.session_printer.options.session_printer_customization_policy
    string    Session printer custom policy
  items.[N].policies.peripherals.device_redirection.camera_redirection.video_compress_enable
    boolean    Indicates whether to enable camera redirection. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.peripherals.device_redirection.camera_redirection.options.camera_frame_rate
    integer    Camera frame rate (FPS). The value ranges from 1 to 30. Default value: **15**
  items.[N].policies.peripherals.device_redirection.camera_redirection.options.camera_max_width
    integer    Camera maximum width (pixel). The value ranges from 1 to 9999. Default value: **3000**
  items.[N].policies.peripherals.device_redirection.camera_redirection.options.camera_max_heigth
    integer    Camera maximum height (pixel). The value ranges from 1 to 9999. Default value: **3000**
  items.[N].policies.peripherals.device_redirection.camera_redirection.options.camera_compression_method
    string    Camera data compression method. The value is **H.264**.
  items.[N].policies.peripherals.device_redirection.twain_redirection_enable
    boolean    Indicates whether to enable TWAIN device redirection. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.peripherals.device_redirection.image_compression_level
    string    Image compression level. Options:
    **none**: no compression
    **low**: highest speed
    **medium**: medium speed
    **high**: lowest speed
    **lossless**
    **low-loss**
    **medium-loss**
    **high-loss**
  items.[N].policies.peripherals.usb_device_common.pcsc_smart_card_enable
    string    Indicates whether to enable PC/SC smartcard redirection. Options:
    **Enable**
    **Closed**
    **Disable**
  items.[N].policies.peripherals.usb_device_common.common_options.remove_smart_card_disconnect_enable
    boolean    Indicates whether to enable smartcard removal to log out of user sessions. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.peripherals.serial_port_redirection.serial_port_enable
    boolean    Specifies whether to enable serial port redirection. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.peripherals.serial_port_redirection.options.auto_connect_enable
    boolean    Indicates whether to enable automatic connection to client serial ports. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.audio.audio_redirection_enable
    boolean    Indicates whether to enable audio redirection. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.audio.play_redirection_enable
    boolean    Indicates whether to enable playback redirection. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.audio.play_classification
    string    Play scenarios. Options:
    **Lossless**
    **Speech Call**
    **Music Play**
    **Automatic Identification**
  items.[N].policies.audio.record_redirection_enable
    boolean    Indicates whether to enable recording redirection. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.audio.record_classification
    string    Recording scenarios. Options:
    **Lossless**
    **Speech Call**
    **Music Record**
    **Automatic Identification**
  items.[N].policies.client.automatic_reconnection_interval
    integer    Automatic reconnection interval (s). The value ranges from 1 to 50. Default value: **5**
  items.[N].policies.client.session_persistence_time
    integer    Session persistence time (s). The value ranges from 0 to 180. Default value: **180**
  items.[N].policies.client.forbid_screen_capture
    boolean    Indicates whether to enable the screen capture prevention policy. Options:
    **false**: no
    **true**: yes
  items.[N].policies.display.display_level
    string    Specifies the display level. Options:
    **LEVEL 1**
    **LEVEL 2**
    **LEVEL 3**
    **LEVEL 4** (default/recommended)
    **LEVEL 5**
  items.[N].policies.display.options.display_bandwidth
    integer    Bandwidth (kbit/s). The value ranges from 256 to 25000. Default value: **20000**
  items.[N].policies.display.options.frame_rate
    integer    Frame rate (FPS). The value ranges from 1 to 60. Default value: **25**
  items.[N].policies.display.options.video_frame_rate
    integer    Video frame rate (FPS). The value ranges from 1 to 60. Default value: **30**
  items.[N].policies.display.options.min_image_cache
    integer    Minimum capacity for image cache (MB). The value ranges from 0 to 300. Default value: **200**
  items.[N].policies.display.options.smoothing_factor
    integer    Lossy compression recognition threshold. The value ranges from 0 to 255. Default value: **60**
  items.[N].policies.display.options.lossless_compression_mode
    string    Lossless compression mode. Options:
    **Basic Compression**
    **Deep Compression**
  items.[N].policies.display.options.deep_compression_options.deep_compression_level
    string    Deep compression level. Options:
    **Level 0**
    **Level 1**
    **Level 2**
    **Level 3**
    **Level 4**
    **Level 5**
    **Level 6**
    **Level 7**
    **Level 8**
    **Level 9**
  items.[N].policies.display.options.lossy_compression_quality
    integer    Lossy compression quality. The value ranges from 20 to 100. Default value: **85**
  items.[N].policies.display.options.color_enhancement_enable
    boolean    Indicates whether to enable color enhancement in office scenarios. Options:
    **false**: no
    **true**: yes
  items.[N].policies.display.options.quality_bandwidth_first
    string    Quality/Bandwidth first. Options:
    **Quality First**: indicates basic compression.
    **Bandwidth First**: indicates deep compression.
  items.[N].policies.display.options.video_bit_rate_options.average_video_bit_rate
    integer    Average video bitrate (kbit/s). The value ranges from 256 to 100000. Default value: **18000**
  items.[N].policies.display.options.peak_video_bit_rate
    integer    Peak video bitrate (kbit/s). The value ranges from 256 to 100000. Default value: **18000**
  items.[N].policies.display.options.video_quality_options.average_video_quality
    integer    Average video quality. The value ranges from 5 to 59. Default value: **15**
  items.[N].policies.display.options.video_quality_options.lowest_video_quality
    integer    Lowest video quality. The value ranges from 5 to 69. Default value: **25**
  items.[N].policies.display.options.video_quality_options.highest_video_quality
    integer    Highest video quality. The value ranges from 1 to 59. Default value: **7**
  items.[N].policies.display.options.gop_size
    integer    GOP size. The value ranges from 0 to 65535. Default value: **100**
  items.[N].policies.display.options.encoding_preset
    string    Encoding preset. Options:
    **Preset 1**
    **Preset 2**
    **Preset 3**
    **Preset 4**
    **Preset 5**
    **Preset 6**
    **Preset 7**
  items.[N].policies.display.rendering_acceleration_enable
    boolean    Indicates whether to enable rendering acceleration. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.display.rendering_acceleration_options.video_acceleration_enhancement_enable
    boolean    Indicates whether to enable video acceleration enhancement configuration. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.display.rendering_acceleration_options.video_optimization_enable
    boolean    Indicates whether to enable video scenario optimization. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.display.rendering_acceleration_options.gpu_color_optimization_enable
    boolean    Indicates whether to enable GPU color optimization. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.display.video_card_memory_size
    integer    GPU card cache (MB). The value ranges from 0 to 64. Default value: **64**
  items.[N].policies.display.driver_delegation_mode_enable
    boolean    Indicates whether to enable the driver hosting mode. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.display.driver_delegation_latency
    integer    Driver delegation delay (*30 ms). The value ranges from 1 to 100. Default value: **80**
  items.[N].policies.display.video_latency
    integer    Video Latency (*30 ms). The value ranges from 1 to 100. Default value: **80**
  items.[N].policies.display.change_resolution_vm
    boolean    Indicates whether to enable computer resolution change. Options:
    **false**: no
    **true**: yes
  items.[N].policies.file_and_clipboard.bypass_in_remote_app_enable
    boolean    Indicates whether to enable two-way bypass in the application aggregation scenario. Options:
    **false**: no
    **true**: yes
  items.[N].policies.file_and_clipboard.file_redirection.redirection_mode
    string    File redirection. Options:
    **DISABLED** (default)
    **READ_ONLY**
    **READ_AND_WRITE**: indicates that files are readable and writable.
  items.[N].policies.file_and_clipboard.file_redirection.options.fluid_control_switch_enable
    boolean    Indicates whether to enable the rate limit function. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.file_and_clipboard.file_redirection.options.fluid_control_options.good_network_latency
    integer    Good network latency threshold (ms). The value ranges from 1 to 1000. Default value: **30**
  items.[N].policies.file_and_clipboard.file_redirection.options.fluid_control_options.normal_network_latency
    integer    Normal network latency threshold (ms). The value ranges from 1 to 1000. Default value: **70**
  items.[N].policies.file_and_clipboard.file_redirection.options.fluid_control_options.poor_network_latency
    integer    Poor network latency threshold (ms). The value ranges from 1 to 1000. Default value: **100**
  items.[N].policies.file_and_clipboard.file_redirection.options.fluid_control_options.reducing_step
    integer    Reducing step (KB). The value ranges from 1 to 100. Default value: **20**
  items.[N].policies.file_and_clipboard.file_redirection.options.fluid_control_options.slow_increasing_step
    integer    Slow increasing step (KB). The value ranges from 1 to 100. Default value: **10**
  items.[N].policies.file_and_clipboard.file_redirection.options.fluid_control_options.quick_increasing_step
    integer    Quick increasing step (KB). The value ranges from 1 to 100. Default value: **20**
  items.[N].policies.file_and_clipboard.file_redirection.options.fluid_control_options.start_speed
    integer    Start speed (KB/s). The value ranges from 1 to 10240. Default value: **1024**
  items.[N].policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_block_size
    integer    Test block size (KB). The value ranges from 64 to 1024. Default value: **64**
  items.[N].policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_time_gap
    integer    Test time gap (ms). The value ranges from 1000 to 100000. Default value: **10000**
  items.[N].policies.file_and_clipboard.file_redirection.options.compression_switch_enable
    boolean    Indicates whether to enable the compression function. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.file_and_clipboard.file_redirection.options.compression_switch_options.compression_threshold
    integer    Compression threshold (byte). The value ranges from 0 to 10240. Default value: **512**
  items.[N].policies.file_and_clipboard.file_redirection.options.compression_switch_options.minimum_compression_rate
    integer    Minimum compression rate. The value ranges from 0 to 1000. Default value: **900**
  items.[N].policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_enable
    boolean    Indicates whether to enable the function of setting the file size in Linux. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_options.linux_file_size_supported_threshold
    integer    File size threshold supported by Linux (Byte). The value ranges from 0 to 4096. Default value: **100**
  items.[N].policies.file_and_clipboard.file_redirection.options.linux_root_mount_switch_enable
    boolean    Indicates whether to enable root directory mount in Linux. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.file_and_clipboard.file_redirection.options.linux_root_dir_list
    string    Mount path of the Linux root directory. Default value: **\home**
  items.[N].policies.file_and_clipboard.file_redirection.options.linux_file_mount_path
    string    Linux file system mount path. Default value: **\media|\Volumes|\swdb\mnt|\home|\storage|\tmp|\run\media**
  items.[N].policies.file_and_clipboard.file_redirection.options.linux_fixed_drive_file_system_format
    string    Linux fixed driver file system format.
  items.[N].policies.file_and_clipboard.file_redirection.options.linux_removable_drive_file_system_format
    string    Linux removable driver file system format. Default value: **vfat|ntfs|msdos|fuseblk|sdcardfs|exfat|fuse.fdredir**
  items.[N].policies.file_and_clipboard.file_redirection.options.linux_cdrom_drive_file_system_format
    string    Linux CD-ROM driver file system format. Default value: **cd9660|iso9660|udf**
  items.[N].policies.file_and_clipboard.file_redirection.options.linux_network_drive_file_system_format
    string    Linux network driver file system format. Default value: **smbfs|afpfs|cifs**
  items.[N].policies.file_and_clipboard.file_redirection.options.path_separator
    string    Path separator. Default value: **|**
  items.[N].policies.file_and_clipboard.file_redirection.options.fixed_drive_enable
    boolean    Indicates whether to enable fixed drives (such as local disks). Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.file_and_clipboard.file_redirection.options.removable_drive_enable
    boolean    Specifies whether to enable removable drives (such as USB flash drives). Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.file_and_clipboard.file_redirection.options.cd_rom_drive_enable
    boolean    Indicates whether to enable the CD-ROM driver. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.file_and_clipboard.file_redirection.options.network_drive_enable
    boolean    Indicates whether to enable the network driver. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.file_and_clipboard.file_redirection.vm_send_file_client
    boolean    Indicates whether to enable the function of sending files from the VM to the client. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.file_and_clipboard.file_redirection.redirection_send_file_options.read_write_speed
    integer    Read write speed (kbit/s). The value ranges from 0 to 2147483647. Default value: **0**
  items.[N].policies.file_and_clipboard.fd_mobile_client_redir_enable
    boolean    Specifies whether to enable mobile client file redirection. Options:
    **false**: no
    **true**: yes
  items.[N].policies.file_and_clipboard.clipboard_redirection
    string    Specifies the clipboard redirection. Options:
    **DISABLED** (default)
    **SERVER_TO_CLIENT_ENABLED**: indicates that clipboard redirection from the server to the client is enabled.
    **CLIENT_TO_SERVER_ENABLED**: indicates that clipboard redirection from the client to the server is enabled.
    **TWO_WAY_ENABLED**: indicates that two-way clipboard redirection is enabled.
  items.[N].policies.file_and_clipboard.clipboard_redirection_options.rich_text_redirection_enable
    boolean    Indicates whether to enable clipboard rich text redirection. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.file_and_clipboard.clipboard_redirection_options.rich_text_clipboard_redirection
    string    Clipboard rich text redirection. Options:
    **DISABLED** (default)
    **SERVER_TO_CLIENT_ENABLED**: indicates that clipboard redirection from the server to the client is enabled.
    **CLIENT_TO_SERVER_ENABLED**: indicates that clipboard redirection from the client to the server is enabled.
    **TWO_WAY_ENABLED**: indicates that two-way clipboard redirection is enabled.
  items.[N].policies.file_and_clipboard.clipboard_redirection_options.clipboard_file_redirection_enable
    boolean    Specifies whether to enable clipboard file redirection. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.file_and_clipboard.clipboard_redirection_options.file_clipboard_redirection
    string    Clipboard file redirection. Options:
    **DISABLED** (default)
    **SERVER_TO_CLIENT_ENABLED**: indicates that clipboard redirection from the server to the client is enabled.
    **CLIENT_TO_SERVER_ENABLED**: indicates that clipboard redirection from the client to the server is enabled.
    **TWO_WAY_ENABLED**: indicates that two-way clipboard redirection is enabled.
  items.[N].policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_cts_enable
    boolean    Whether to limit the character length for clipboard redirection from local devices to VMs. Options:
    **false**: no
    **true**: yes
  items.[N].policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_cts
    integer    Maximum number of characters for clipboard redirection from local devices to VMs.
  items.[N].policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_stc_enable
    boolean    Whether to limit the character length for clipboard redirection from VMs to local devices. Options:
    **false**: disabled
    **true**: enabled
  items.[N].policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_stc
    integer    Whether to limit the character length for clipboard redirection from VMs to local devices.
  items.[N].policies.session.sbc.sbc_automatic_disconnection
    string    Connection policy.
    - **DISABLED**
    - **AUTO_DISCONNECT**
    - **AUTO_LOCK**: auto screen lock
  items.[N].policies.session.sbc.sbc_automatic_disconnection_options.disconnection_waiting_time
    integer    Waiting time (minute)
  items.[N].policies.session.sbc.sbc_automatic_disconnection_options.sbc_auto_logout
    boolean    Indicates whether to enable automatic logout. Options: **false**: yes **true**: no
  items.[N].policies.session.sbc.sbc_automatic_disconnection_options.auto_logout_options.sbc_logout_waiting_time
    integer    Disconnection waiting time (minute)
  items.[N].policies.virtual_channel.virtual_channel_control_enable
    boolean    Indicates whether to enable virtual channel policy control. Options: **false**: no; **true**: yes.
  items.[N].policies.virtual_channel.options.custom_virtual_channel_name
    string    Custom virtual channel name
  items.[N].policies.virtual_channel.options.virtual_channel_plugin_details
    string    Virtual channel plug-in details (Base64)
  items.[N].policies.virtual_channel.options.third_party_plugin_name
    string    Third-party plug-in name
  items.[N].policies.keyboard_mouse.mouse_feedback
    string    VM mouse feedback. Options:
    **SELFADAPTION**: self-adaptive mouse feedback
    **FORCE**: forcible mouse feedback
    **CLOSE** mouse feedback disabled
  items.[N].policies.keyboard_mouse.mouse_simulation_mode
    string    VM mouse simulation mode. Options:
    **ABSOLUTE_POSITION**: absolute position simulation
    **RELATIVE_POSITION**: relative position simulation
  items.[N].policies.keyboard_mouse.external_cursor_feedback
    boolean    Indicates whether to enable VM external cursor feedback. Options:
    **false**: no;
    **true**: yes.
  items.[N].policies.bandwidth.intelligent_data_transport_flag
    string    Indicates whether to enable Intelligent Display Transport (IDT). The value can be **DISABLE**, **ENABLE**, or **DIAGNOSTIC** (diagnosis mode).
  items.[N].policies.bandwidth.total_bandwidth_control_enable
    boolean    Indicates whether to enable total bandwidth control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.options.total_bandwidth_control_value
    integer    Total bandwidth control value (kbit/s). The value ranges from 10000 to 1000000. Default value: **30000**
  items.[N].policies.bandwidth.options.display_bandwidth_percentage_enable
    boolean    Indicates whether to enable display bandwidth percentage control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.options.display_bandwidth_percentage_options.display_bandwidth_percentage_value
    integer    Display bandwidth control value (%). The value ranges from 0 to 100. Default value: **65**
  items.[N].policies.bandwidth.options.multimedia_bandwidth_percentage_enable
    boolean    Indicates whether to enable multimedia bandwidth percentage control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.options.multimedia_bandwidth_percentage_options.multimedia_bandwidth_percentage_value
    integer    Multimedia bandwidth control value (%). The value ranges from 0 to 100. Default value: **50**
  items.[N].policies.bandwidth.options.usb_bandwidth_percentage_enable
    boolean    Indicates whether to enable USB bandwidth percentage control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.options.usb_bandwidth_percentage_options.usb_bandwidth_percentage_value
    integer    USB bandwidth control value (%). The value ranges from 0 to 100. Default value: **100**
  items.[N].policies.bandwidth.options.pcsc_bandwidth_percentage_enable
    boolean    Indicates whether to enable PCSC bandwidth percentage control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.options.pcsc_bandwidth_percentage_options.pcsc_bandwidth_percentage_value
    integer    PCSC bandwidth control value (%). The value ranges from 0 to 100. Default value: **5**
  items.[N].policies.bandwidth.options.twain_bandwidth_percentage_enable
    boolean    Indicates whether to enable TWAIN bandwidth percentage control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.options.twain_bandwidth_percentage_options.twain_bandwidth_percentage_value
    integer    TWAIN bandwidth control value (%). The value ranges from 0 to 100. Default value: **15**
  items.[N].policies.bandwidth.options.printer_bandwidth_percentage_enable
    boolean    Indicates whether to enable printer bandwidth percentage control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.options.printer_bandwidth_percentage_options.printer_bandwidth_percentage_value
    integer    Printer bandwidth control value (%). The value ranges from 0 to 100. Default value: **5**
  items.[N].policies.bandwidth.options.com_bandwidth_percentage_enable
    boolean    Indicates whether to enable serial port bandwidth percentage control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.options.com_bandwidth_percentage_options.com_bandwidth_percentage_value
    integer    Serial port bandwidth control value (%). The value ranges from 0 to 100. Default value: **3**
  items.[N].policies.bandwidth.options.file_redirection_bandwidth_percentage_enable
    boolean    Indicates whether to enable file redirection bandwidth percentage control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.options.file_redirection_bandwidth_percentage_options.file_redirection_bandwidth_percentage_value
    integer    File redirection bandwidth control value (%). The value ranges from 0 to 100. Default value: **30**
  items.[N].policies.bandwidth.options.clipboard_bandwidth_percentage_enable
    boolean    Indicates whether to enable clipboard bandwidth percentage control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.options.clipboard_bandwidth_percentage_options.clipboard_bandwidth_percentage_value
    integer    Clipboard bandwidth control value (%). The value ranges from 0 to 100. Default value: **3**
  items.[N].policies.bandwidth.options.secure_channel_bandwidth_percentage_enable
    boolean    Indicates whether to enable secure channel bandwidth percentage control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.options.secure_channel_bandwidth_percentage_options.secure_channel_bandwidth_percentage_value
    integer    Secure channel bandwidth control value (%). The value ranges from 0 to 100. Default value: **30**
  items.[N].policies.bandwidth.options.camera_bandwidth_percentage_enable
    boolean    Indicates whether to enable camera bandwidth percentage control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.options.camera_bandwidth_percentage_options.camera_bandwidth_percentage_value
    integer    Camera bandwidth control value (%). The value ranges from 0 to 100. Default value: **30**
  items.[N].policies.bandwidth.options.virtual_channel_bandwidth_percentage_enable
    boolean    Indicates whether to enable virtual channel bandwidth percentage control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.options.virtual_channel_bandwidth_percentage_options.virtual_channel_bandwidth_percentage_value
    integer    Virtual channel bandwidth control value (%). The value ranges from 0 to 100. Default value: **65**
  items.[N].policies.bandwidth.display_bandwidth_control_enable
    boolean    Indicates whether to enable display bandwidth control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.display_bandwidth_control_options.display_bandwidth_control_value
    integer    Display bandwidth control value (kbit/s). The value ranges from 500 to 50000. Default value: **20000**
  items.[N].policies.bandwidth.multimedia_bandwidth_control_enable
    boolean    Indicates whether to enable multimedia bandwidth control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.multimedia_bandwidth_control_options.multimedia_bandwidth_control_value
    integer    Multimedia bandwidth control value (kbit/s). The value ranges from 5000 to 20000. Default value: **15000**
  items.[N].policies.bandwidth.usb_bandwidth_control_enable
    boolean    Indicates whether to enable USB bandwidth control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.usb_bandwidth_control_options.usb_bandwidth_control_value
    integer    USB bandwidth control value (kbit/s). The value ranges from 1000 to 30000. Default value: **30000**
  items.[N].policies.bandwidth.pcsc_bandwidth_control_enable
    boolean    Indicates whether to enable PCSC control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.pcsc_bandwidth_control_options.pcsc_bandwidth_control_value
    integer    PCSC bandwidth control value (kbit/s). The value ranges from 1000 to 5000. Default value: **2000**
  items.[N].policies.bandwidth.twain_bandwidth_control_enable
    boolean    Indicates whether to enable TWAIN bandwidth control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.twain_bandwidth_control_options.twain_bandwidth_control_value
    integer    TWAIN bandwidth control value (kbit/s). The value ranges from 2000 to 10000. Default value: **5000**
  items.[N].policies.bandwidth.printer_bandwidth_control_enable
    boolean    Indicates whether to enable printer bandwidth control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.printer_bandwidth_control_options.printer_bandwidth_control_value
    integer    Printer bandwidth control value (kbit/s). The value ranges from 1000 to 5000. Default value: **2000**
  items.[N].policies.bandwidth.com_bandwidth_control_enable
    boolean    Indicates whether to enable serial port bandwidth control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.com_bandwidth_control_options.com_bandwidth_control_value
    integer    Serial port bandwidth control value (kbit/s). The value ranges from 500 to 2000. Default value: **1000**
  items.[N].policies.bandwidth.file_redirection_bandwidth_control_enable
    boolean    Indicates whether to enable file redirection bandwidth control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.file_redirection_bandwidth_control_options.file_redirection_bandwidth_control_value
    integer    File redirection bandwidth control value (kbit/s). The value ranges from 500 to 20000. Default value: **10000**
  items.[N].policies.bandwidth.clipboard_bandwidth_control_enable
    boolean    Indicates whether to enable clipboard bandwidth control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.clipboard_bandwidth_control_options.clipboard_bandwidth_control_value
    integer    Clipboard bandwidth control value (kbit/s). The value ranges from 100 to 2000. Default value: **1000**
  items.[N].policies.bandwidth.secure_channel_bandwidth_control_enable
    boolean    Indicates whether to enable secure channel bandwidth control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.secure_channel_bandwidth_control_options.secure_channel_bandwidth_control_value
    integer    Secure channel bandwidth control value (kbit/s). The value ranges from 500 to 20000. Default value: **10000**
  items.[N].policies.bandwidth.camera_bandwidth_control_enable
    boolean    Indicates whether to enable camera bandwidth control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.camera_bandwidth_control_options.camera_bandwidth_control_value
    integer    Camera bandwidth control value (kbit/s). The value ranges from 0 to 10000. Default value: **10000**
  items.[N].policies.bandwidth.virtual_channel_bandwidth_control_enable
    boolean    Indicates whether to enable virtual channel bandwidth control. Options: **false**: no; **true**: yes.
  items.[N].policies.bandwidth.virtual_channel_bandwidth_control_options.virtual_channel_bandwidth_control_value
    integer    Virtual channel bandwidth control value (kbit/s). The value ranges from 500 to 20000. Default value: **20000**
  items.[N].policies.custom.custom_configuration1_enable
    boolean    Indicates whether to enable custom policy configuration item 1. Options:
    **false**: no
    **true**: yes
  items.[N].policies.custom.options.custom_configuration1_rule
    string    Configuration item 1
  items.[N].policies.custom.options.rail_transparent_config.select_policy
    integer    Policy configuration principle.
  items.[N].policies.custom.options.rail_transparent_config.transparent_list_custom
    string    Configuration item.
  items.[N].policies.cloud_storage.cloud_storage_enable
    boolean    Whether to enable cloud storage:
    **false**: disabled
    **true**: enabled
  items.[N].policies.cloud_storage.options.cloud_storage_rule
    string    Configuration item.
  items.[N].policies.user_profile.user_profile_enable
    boolean    Whether to enable profile roaming.
    **false**: disabled
    **true**: enabled
  items.[N].policies.user_profile.options.user_profile_rule
    string    Configuration item.
  items.[N].policies.user_profile.options.redir_exclude_common_folders
    string    Excludes common folders.
  items.[N].policies.user_profile.options.redir_exclude_copy0s
    string    Prohibits custom folders/**copy base** = **0**, **copy back** = **0**.
  items.[N].policies.user_profile.options.redir_exclude_copy1s
    string    Prohibits custom folders/**copy base** = **0**, **copy back** = **1**.
  items.[N].policies.user_profile.options.redir_exclude_copy2s
    string    Prohibits custom folders/**copy base** = **1**, **copy back** = **0**.
  items.[N].policies.user_profile.options.redir_exclude_copy3s
    string    Prohibits custom folders/**copy base** = **1**, **copy back** = **1**.
  items.[N].policies.user_profile.options.redir_exclude_includes
    string    Allows for customized folders.
  items.[N].policies.url_redirection.url_redirection_enable
    boolean    URL redirection status.
    **false**: disabled
    **true**: enabled
  items.[N].policies.url_redirection.options.url_include_list
    string    URLs that are allowed for redirection.
  items.[N].policies.url_redirection.options.url_exclude_list
    string    URLs that are rejected for redirection.
  items.[N].policies.folder_redirection.folder_redirection_status
    integer    Folder redirection status.
    **0**: disabled
    **1**: enabled
    **2**: not configured
  items.[N].policies.folder_redirection.options.relative_path
    string    Location of the target folder.
  items.[N].policies.folder_redirection.options.storage_paths
    string    User storage path.
  items.[N].policies.folder_redirection.options.include_common_folders
    integer    Folder option.
  items.[N].policies.folder_redirection_v2.folder_redirection_v2_status
    integer    Folder redirection status.
    0: disabled.
    1: enabled.
  items.[N].policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_status
    integer    Folder redirection status.
    0: not selected.
    1: selected.
  items.[N].policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_redirection_type
    integer    Folder redirection type.
    0: remote.
    1: local.
  items.[N].policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_storage_path
    string    User storage path for folder redirection (v2).
  items.[N].policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_relative_path
    string    Location of the target folder.
  items.[N].policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_exclusive_rights
    integer    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  items.[N].policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_move_contents
    integer    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_move_content_on_policy_removal
    integer    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.desktop_configurations.desktop_status
    integer    Folder redirection status.
    0: not selected.
    1: selected.
  items.[N].policies.folder_redirection_v2.options.desktop_configurations.desktop_redirection_type
    integer    Folder redirection type.
    0: remote.
    1: local.
  items.[N].policies.folder_redirection_v2.options.desktop_configurations.desktop_storage_path
    string    User storage path for folder redirection (v2).
  items.[N].policies.folder_redirection_v2.options.desktop_configurations.desktop_relative_path
    string    Location of the target folder.
  items.[N].policies.folder_redirection_v2.options.desktop_configurations.desktop_exclusive_rights
    integer    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  items.[N].policies.folder_redirection_v2.options.desktop_configurations.desktop_move_contents
    integer    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.desktop_configurations.desktop_move_content_on_policy_removal
    integer    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.start_menu_configurations.start_menu_status
    integer    Folder redirection status.
    0: not selected.
    1: selected.
  items.[N].policies.folder_redirection_v2.options.start_menu_configurations.start_menu_redirection_type
    integer    Folder redirection type.
    0: remote.
    1: local.
  items.[N].policies.folder_redirection_v2.options.start_menu_configurations.start_menu_storage_path
    string    User storage path for folder redirection (v2).
  items.[N].policies.folder_redirection_v2.options.start_menu_configurations.start_menu_relative_path
    string    Location of the target folder.
  items.[N].policies.folder_redirection_v2.options.start_menu_configurations.start_menu_exclusive_rights
    integer    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  items.[N].policies.folder_redirection_v2.options.start_menu_configurations.start_menu_move_contents
    integer    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.start_menu_configurations.start_menu_move_content_on_policy_removal
    integer    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.documents_configurations.documents_status
    integer    Folder redirection status.
    0: not selected.
    1: selected.
  items.[N].policies.folder_redirection_v2.options.documents_configurations.documents_redirection_type
    integer    Folder redirection type.
    0: remote.
    1: local.
  items.[N].policies.folder_redirection_v2.options.documents_configurations.documents_storage_path
    string    User storage path for folder redirection (v2).
  items.[N].policies.folder_redirection_v2.options.documents_configurations.documents_relative_path
    string    Location of the target folder.
  items.[N].policies.folder_redirection_v2.options.documents_configurations.documents_exclusive_rights
    integer    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  items.[N].policies.folder_redirection_v2.options.documents_configurations.documents_move_contents
    integer    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.documents_configurations.documents_move_content_on_policy_removal
    integer    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.pictures_configurations.pictures_status
    integer    Folder redirection status.
    0: not selected.
    1: selected.
  items.[N].policies.folder_redirection_v2.options.pictures_configurations.pictures_redirection_type
    integer    Folder redirection type.
    0: remote.
    1: local.
  items.[N].policies.folder_redirection_v2.options.pictures_configurations.pictures_storage_path
    string    User storage path for folder redirection (v2).
  items.[N].policies.folder_redirection_v2.options.pictures_configurations.pictures_relative_path
    string    Location of the target folder.
  items.[N].policies.folder_redirection_v2.options.pictures_configurations.pictures_exclusive_rights
    integer    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  items.[N].policies.folder_redirection_v2.options.pictures_configurations.pictures_move_contents
    integer    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.pictures_configurations.pictures_move_content_on_policy_removal
    integer    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.music_configurations.music_status
    integer    Folder redirection status.
    0: not selected.
    1: selected.
  items.[N].policies.folder_redirection_v2.options.music_configurations.music_redirection_type
    integer    Folder redirection type.
    0: remote.
    1: local.
  items.[N].policies.folder_redirection_v2.options.music_configurations.music_storage_path
    string    User storage path for folder redirection (v2).
  items.[N].policies.folder_redirection_v2.options.music_configurations.music_relative_path
    string    Location of the target folder.
  items.[N].policies.folder_redirection_v2.options.music_configurations.music_exclusive_rights
    integer    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  items.[N].policies.folder_redirection_v2.options.music_configurations.music_move_contents
    integer    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.music_configurations.music_move_content_on_policy_removal
    integer    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.videos_configurations.videos_status
    integer    Folder redirection status.
    0: not selected.
    1: selected.
  items.[N].policies.folder_redirection_v2.options.videos_configurations.videos_redirection_type
    integer    Folder redirection type.
    0: remote.
    1: local.
  items.[N].policies.folder_redirection_v2.options.videos_configurations.videos_storage_path
    string    User storage path for folder redirection (v2).
  items.[N].policies.folder_redirection_v2.options.videos_configurations.videos_relative_path
    string    Location of the target folder.
  items.[N].policies.folder_redirection_v2.options.videos_configurations.videos_exclusive_rights
    integer    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  items.[N].policies.folder_redirection_v2.options.videos_configurations.videos_move_contents
    integer    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.videos_configurations.videos_move_content_on_policy_removal
    integer    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.favorites_configurations.favorites_status
    integer    Folder redirection status.
    0: not selected.
    1: selected.
  items.[N].policies.folder_redirection_v2.options.favorites_configurations.favorites_redirection_type
    integer    Folder redirection type.
    0: remote.
    1: local.
  items.[N].policies.folder_redirection_v2.options.favorites_configurations.favorites_storage_path
    string    User storage path for folder redirection (v2).
  items.[N].policies.folder_redirection_v2.options.favorites_configurations.favorites_relative_path
    string    Location of the target folder.
  items.[N].policies.folder_redirection_v2.options.favorites_configurations.favorites_exclusive_rights
    integer    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  items.[N].policies.folder_redirection_v2.options.favorites_configurations.favorites_move_contents
    integer    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.favorites_configurations.favorites_move_content_on_policy_removal
    integer    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.contacts_configurations.contacts_status
    integer    Folder redirection status.
    0: not selected.
    1: selected.
  items.[N].policies.folder_redirection_v2.options.contacts_configurations.contacts_redirection_type
    integer    Folder redirection type.
    0: remote.
    1: local.
  items.[N].policies.folder_redirection_v2.options.contacts_configurations.contacts_storage_path
    string    User storage path for folder redirection (v2).
  items.[N].policies.folder_redirection_v2.options.contacts_configurations.contacts_relative_path
    string    Location of the target folder.
  items.[N].policies.folder_redirection_v2.options.contacts_configurations.contacts_exclusive_rights
    integer    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  items.[N].policies.folder_redirection_v2.options.contacts_configurations.contacts_move_contents
    integer    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.contacts_configurations.contacts_move_content_on_policy_removal
    integer    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.downloads_configurations.downloads_status
    integer    Folder redirection status.
    0: not selected.
    1: selected.
  items.[N].policies.folder_redirection_v2.options.downloads_configurations.downloads_redirection_type
    integer    Folder redirection type.
    0: remote.
    1: local.
  items.[N].policies.folder_redirection_v2.options.downloads_configurations.downloads_storage_path
    string    User storage path for folder redirection (v2).
  items.[N].policies.folder_redirection_v2.options.downloads_configurations.downloads_relative_path
    string    Location of the target folder.
  items.[N].policies.folder_redirection_v2.options.downloads_configurations.downloads_exclusive_rights
    integer    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  items.[N].policies.folder_redirection_v2.options.downloads_configurations.downloads_move_contents
    integer    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.downloads_configurations.downloads_move_content_on_policy_removal
    integer    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.links_configurations.links_status
    integer    Folder redirection status.
    0: not selected.
    1: selected.
  items.[N].policies.folder_redirection_v2.options.links_configurations.links_redirection_type
    integer    Folder redirection type.
    0: remote.
    1: local.
  items.[N].policies.folder_redirection_v2.options.links_configurations.links_storage_path
    string    User storage path for folder redirection (v2).
  items.[N].policies.folder_redirection_v2.options.links_configurations.links_relative_path
    string    Location of the target folder.
  items.[N].policies.folder_redirection_v2.options.links_configurations.links_exclusive_rights
    integer    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  items.[N].policies.folder_redirection_v2.options.links_configurations.links_move_contents
    integer    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.links_configurations.links_move_content_on_policy_removal
    integer    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.searches_configurations.searches_status
    integer    Folder redirection status.
    0: not selected.
    1: selected.
  items.[N].policies.folder_redirection_v2.options.searches_configurations.searches_redirection_type
    integer    Folder redirection type.
    0: remote.
    1: local.
  items.[N].policies.folder_redirection_v2.options.searches_configurations.searches_storage_path
    string    User storage path for folder redirection (v2).
  items.[N].policies.folder_redirection_v2.options.searches_configurations.searches_relative_path
    string    Location of the target folder.
  items.[N].policies.folder_redirection_v2.options.searches_configurations.searches_exclusive_rights
    integer    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  items.[N].policies.folder_redirection_v2.options.searches_configurations.searches_move_contents
    integer    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.searches_configurations.searches_move_content_on_policy_removal
    integer    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.saved_games_configurations.saved_games_status
    integer    Folder redirection status.
    0: not selected.
    1: selected.
  items.[N].policies.folder_redirection_v2.options.saved_games_configurations.saved_games_redirection_type
    integer    Folder redirection type.
    0: remote.
    1: local.
  items.[N].policies.folder_redirection_v2.options.saved_games_configurations.saved_games_storage_path
    string    User storage path for folder redirection (v2).
  items.[N].policies.folder_redirection_v2.options.saved_games_configurations.saved_games_relative_path
    string    Location of the target folder.
  items.[N].policies.folder_redirection_v2.options.saved_games_configurations.saved_games_exclusive_rights
    integer    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  items.[N].policies.folder_redirection_v2.options.saved_games_configurations.saved_games_move_contents
    integer    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  items.[N].policies.folder_redirection_v2.options.saved_games_configurations.saved_games_move_content_on_policy_removal
    integer    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  items.[N].policies.user_profile_management.upm_status
    integer    User configuration status.
    **0**: disabled
    **1**: enabled
    **2**: not configured
  items.[N].policies.user_profile_management.options.profiles.vhd_write_back
    string    VHD session write-back status.
    **0**: disabled
    **1**: enabled
    **2**: not configured
  items.[N].create_time
    string    Policy group creation time
  items.[N].update_time
    string    Policy group update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 31,
  "items": [
    {
      "create_time": "2023-06-01T14:45:21.566Z",
      "description": "Policy group description 01271237542",
      "id": "574141368704696320",
      "name": "updatePolicy_20230601144442564522",
      "policies": {
        "audio": {
          "audio_redirection_enable": true,
          "play_classification": "Music Play",
          "play_redirection_enable": true,
          "record_classification": "Speech Call",
          "record_redirection_enable": true
        },
        "bandwidth": {
          "camera_bandwidth_control_enable": false,
          "camera_bandwidth_control_options": {
            "camera_bandwidth_control_value": 10000
          },
          "clipboard_bandwidth_control_enable": false,
          "clipboard_bandwidth_control_options": {
            "clipboard_bandwidth_control_value": 1000
          },
          "com_bandwidth_control_enable": false,
          "com_bandwidth_control_options": {
            "com_bandwidth_control_value": 1000
          },
          "display_bandwidth_control_enable": false,
          "display_bandwidth_control_options": {
            "display_bandwidth_control_value": 20000
          },
          "file_redirection_bandwidth_control_enable": false,
          "file_redirection_bandwidth_control_options": {
            "file_redirection_bandwidth_control_value": 10000
          },
          "intelligent_data_transport_flag": "DISABLE",
          "multimedia_bandwidth_control_enable": false,
          "multimedia_bandwidth_control_options": {
            "multimedia_bandwidth_control_value": 15000
          },
          "options": {
            "camera_bandwidth_percentage_enable": false,
            "camera_bandwidth_percentage_options": {
              "camera_bandwidth_percentage_value": 30
            },
            "clipboard_bandwidth_percentage_enable": false,
            "clipboard_bandwidth_percentage_options": {
              "clipboard_bandwidth_percentage_value": 3
            },
            "com_bandwidth_percentage_enable": false,
            "com_bandwidth_percentage_options": {
              "com_bandwidth_percentage_value": 3
            },
            "display_bandwidth_percentage_enable": false,
            "display_bandwidth_percentage_options": {
              "display_bandwidth_percentage_value": 65
            },
            "file_redirection_bandwidth_percentage_enable": false,
            "file_redirection_bandwidth_percentage_options": {
              "file_redirection_bandwidth_percentage_value": 30
            },
            "multimedia_bandwidth_percentage_enable": false,
            "multimedia_bandwidth_percentage_options": {
              "multimedia_bandwidth_percentage_value": 50
            },
            "pcsc_bandwidth_percentage_enable": false,
            "pcsc_bandwidth_percentage_options": {
              "pcsc_bandwidth_percentage_value": 5
            },
            "printer_bandwidth_percentage_enable": false,
            "printer_bandwidth_percentage_options": {
              "printer_bandwidth_percentage_value": 5
            },
            "secure_channel_bandwidth_percentage_enable": false,
            "secure_channel_bandwidth_percentage_options": {
              "secure_channel_bandwidth_percentage_value": 30
            },
            "total_bandwidth_control_value": 30000,
            "twain_bandwidth_percentage_enable": false,
            "twain_bandwidth_percentage_options": {
              "twain_bandwidth_percentage_value": 15
            },
            "usb_bandwidth_percentage_enable": false,
            "usb_bandwidth_percentage_options": {
              "usb_bandwidth_percentage_value": 100
            },
            "virtual_channel_bandwidth_percentage_enable": false,
            "virtual_channel_bandwidth_percentage_options": {
              "virtual_channel_bandwidth_percentage_value": 65
            }
          },
          "pcsc_bandwidth_control_enable": false,
          "pcsc_bandwidth_control_options": {
            "pcsc_bandwidth_control_value": 2000
          },
          "printer_bandwidth_control_enable": false,
          "printer_bandwidth_control_options": {
            "printer_bandwidth_control_value": 2000
          },
          "secure_channel_bandwidth_control_enable": false,
          "secure_channel_bandwidth_control_options": {
            "secure_channel_bandwidth_control_value": 10000
          },
          "total_bandwidth_control_enable": false,
          "twain_bandwidth_control_enable": false,
          "twain_bandwidth_control_options": {
            "twain_bandwidth_control_value": 5000
          },
          "usb_bandwidth_control_enable": false,
          "usb_bandwidth_control_options": {
            "usb_bandwidth_control_value": 30000
          },
          "virtual_channel_bandwidth_control_enable": false,
          "virtual_channel_bandwidth_control_options": {
            "virtual_channel_bandwidth_control_value": 20000
          }
        },
        "client": {
          "automatic_reconnection_interval": 5,
          "forbid_screen_capture": false,
          "session_persistence_time": 180
        },
        "custom": {
          "custom_configuration1_enable": true,
          "options": {
            "custom_configuration1_rule": ""
          }
        },
        "display": {
          "change_resolution_vm": false,
          "display_level": "LEVEL4",
          "driver_delegation_latency": 80,
          "driver_delegation_mode_enable": false,
          "options": {
            "color_enhancement_enable": false,
            "deep_compression_options": {
              "deep_compression_level": "Compression grade 0"
            },
            "display_bandwidth": 20000,
            "encoding_preset": "Preset 1",
            "frame_rate": 25,
            "gop_size": 100,
            "lossless_compression_mode": "Basic Compression",
            "lossy_compression_quality": 85,
            "min_image_cache": 200,
            "peak_video_bit_rate": 18000,
            "quality_bandwidth_first": "Quality First",
            "smoothing_factor": 60,
            "video_bit_rate_options": {
              "average_video_bit_rate": 18000
            },
            "video_frame_rate": 30,
            "video_quality_options": {
              "average_video_quality": 15,
              "highest_video_quality": 7,
              "lowest_video_quality": 25
            }
          },
          "rendering_acceleration_enable": false,
          "rendering_acceleration_options": {
            "gpu_color_optimization_enable": false,
            "video_acceleration_enhancement_enable": true,
            "video_optimization_enable": false
          },
          "video_card_memory_size": 64,
          "video_latency": 80
        },
        "file_and_clipboard": {
          "bypass_in_remote_app_enable": true,
          "clipboard_redirection": "DISABLED",
          "clipboard_redirection_options": {
            "clipboard_file_redirection_enable": true,
            "file_clipboard_redirection": "DISABLED",
            "rich_text_clipboard_redirection": "DISABLED",
            "rich_text_redirection_enable": true
          },
          "fd_mobile_client_redir_enable": true,
          "file_redirection": {
            "options": {
              "cd_rom_drive_enable": true,
              "compression_switch_enable": false,
              "compression_switch_options": {
                "compression_threshold": 512,
                "minimum_compression_rate": 900
              },
              "fixed_drive_enable": true,
              "fluid_control_options": {
                "good_network_latency": 30,
                "normal_network_latency": 70,
                "poor_network_latency": 100,
                "quick_increasing_step": 20,
                "reducing_step": 20,
                "slow_increasing_step": 10,
                "start_speed": 1024,
                "test_block_size": 64,
                "test_time_gap": 10000
              },
              "fluid_control_switch_enable": false,
              "linux_cdrom_drive_file_system_format": "cd9660|iso9660|udf",
              "linux_file_mount_path": "\\\\\\\\media|\\\\\\\\Volumes|\\\\\\\\swdb\\\\\\\\mnt|\\\\\\\\home|\\\\\\\\storage|\\\\\\\\tmp|\\\\\\\\run\\\\\\\\media",
              "linux_file_size_supported_enable": true,
              "linux_file_size_supported_options": {
                "linux_file_size_supported_threshold": 100
              },
              "linux_fixed_drive_file_system_format": "",
              "linux_network_drive_file_system_format": "smbfs|afpfs|cifs",
              "linux_removable_drive_file_system_format": "vfat|ntfs|msdos|fuseblk|sdcardfs|exfat|fuse.fdredir",
              "linux_root_dir_list": "\\\\\\\\var\\\\\\\\log",
              "linux_root_mount_switch_enable": true,
              "network_drive_enable": true,
              "path_separator": "|",
              "removable_drive_enable": true
            },
            "redirection_mode": "DISABLED",
            "redirection_send_file_options": {
              "read_write_speed": 0
            },
            "vm_send_file_client": false
          }
        },
        "keyboard_mouse": {
          "external_cursor_feedback": false,
          "mouse_feedback": "SELFADAPTION",
          "mouse_simulation_mode": "ABSOLUTE_POSITION"
        },
        "peripherals": {
          "device_redirection": {
            "camera_redirection": {
              "options": {
                "camera_compression_method": "H.264",
                "camera_frame_rate": 15,
                "camera_max_heigth": 3000,
                "camera_max_width": 3000
              },
              "video_compress_enable": true
            },
            "image_compression_level": "medium",
            "printer_redirection": {
              "options": {
                "sync_client_default_printer_enable": true,
                "universal_printer_driver": "Default"
              },
              "printer_enable": true
            },
            "session_printer": {
              "options": {
                "session_printer_customization_policy": ""
              },
              "session_printer_enable": false
            },
            "twain_redirection_enable": true
          },
          "serial_port_redirection": {
            "options": {
              "auto_connect_enable": false
            },
            "serial_port_enable": false
          },
          "usb_device_common": {
            "common_options": {
              "remove_smart_card_disconnect_enable": false
            },
            "pcsc_smart_card_enable": "Disable"
          },
          "usb_port_redirection": {
            "options": {
              "network_devices_enable": false,
              "other_usb_devices_enable": false,
              "usb_image_enable": true,
              "usb_printer_enable": true,
              "usb_redirection_customization_policy": "",
              "usb_redirection_mode": "Classical mode",
              "usb_smart_card_enable": true,
              "usb_storage_enable": false,
              "usb_video_enable": true,
              "wireless_devices_enable": false
            },
            "usb_enable": true
          }
        },
        "session": {
          "sbc": {
            "sbc_automatic_disconnection": "DISABLED",
            "sbc_automatic_disconnection_options": {
              "auto_logout_options": {
                "sbc_logout_waiting_time": 1440
              },
              "disconnection_waiting_time": 10,
              "sbc_auto_logout": false
            }
          }
        },
        "virtual_channel": {
          "options": {
            "custom_virtual_channel_name": "",
            "third_party_plugin_name": "",
            "virtual_channel_plugin_details": ""
          },
          "virtual_channel_control_enable": false
        }
      },
      "priority": 1,
      "targets": [
        {
          "target_id": "1010101012",
          "target_name": "user0012",
          "target_type": "USER"
        }
      ],
      "update_time": "2023-06-01T14:45:21.566Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
