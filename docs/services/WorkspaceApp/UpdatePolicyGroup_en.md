# UpdatePolicyGroup

Modifies a specified policy group.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/policy-groups/{{policy_group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_group_id
    required    string    path    Policy group ID
  --policy_group.policy_group_name
    required    string    body    Policy group name. Requirements:
    1. Contain letters, digits, and underscores (_) and cannot contain spaces.
    2. Contain 1 to 55 characters.
  --policy_group.description
    optional    string    body    Policy group description
  --policy_group.policies.audio.audio_redirection_enable
    optional    boolean    body    Indicates whether to enable audio redirection. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.audio.play_classification
    optional    string    body    Play scenarios. Options:
    **Lossless**
    **Speech Call**
    **Music Play**
    **Automatic Identification**
  --policy_group.policies.audio.play_redirection_enable
    optional    boolean    body    Indicates whether to enable playback redirection. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.audio.record_classification
    optional    string    body    Recording scenarios. Options:
    **Lossless**
    **Speech Call**
    **Music Record**
    **Automatic Identification**
  --policy_group.policies.audio.record_redirection_enable
    optional    boolean    body    Indicates whether to enable recording redirection. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.bandwidth.camera_bandwidth_control_enable
    optional    boolean    body    Indicates whether to enable camera bandwidth control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.camera_bandwidth_control_options.camera_bandwidth_control_value
    optional    integer    body    Camera bandwidth control value (kbit/s). The value ranges from 0 to 10000. Default value: **10000**
  --policy_group.policies.bandwidth.clipboard_bandwidth_control_enable
    optional    boolean    body    Indicates whether to enable clipboard bandwidth control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.clipboard_bandwidth_control_options.clipboard_bandwidth_control_value
    optional    integer    body    Clipboard bandwidth control value (kbit/s). The value ranges from 100 to 2000. Default value: **1000**
  --policy_group.policies.bandwidth.com_bandwidth_control_enable
    optional    boolean    body    Indicates whether to enable serial port bandwidth control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.com_bandwidth_control_options.com_bandwidth_control_value
    optional    integer    body    Serial port bandwidth control value (kbit/s). The value ranges from 500 to 2000. Default value: **1000**
  --policy_group.policies.bandwidth.display_bandwidth_control_enable
    optional    boolean    body    Indicates whether to enable display bandwidth control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.display_bandwidth_control_options.display_bandwidth_control_value
    optional    integer    body    Display bandwidth control value (kbit/s). The value ranges from 500 to 50000. Default value: **20000**
  --policy_group.policies.bandwidth.file_redirection_bandwidth_control_enable
    optional    boolean    body    Indicates whether to enable file redirection bandwidth control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.file_redirection_bandwidth_control_options.file_redirection_bandwidth_control_value
    optional    integer    body    File redirection bandwidth control value (kbit/s). The value ranges from 500 to 20000. Default value: **10000**
  --policy_group.policies.bandwidth.intelligent_data_transport_flag
    optional    string    body    Indicates whether to enable Intelligent Display Transport (IDT). The value can be **DISABLE**, **ENABLE**, or **DIAGNOSTIC** (diagnosis mode).
  --policy_group.policies.bandwidth.multimedia_bandwidth_control_enable
    optional    boolean    body    Indicates whether to enable multimedia bandwidth control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.multimedia_bandwidth_control_options.multimedia_bandwidth_control_value
    optional    integer    body    Multimedia bandwidth control value (kbit/s). The value ranges from 5000 to 20000. Default value: **15000**
  --policy_group.policies.bandwidth.options.camera_bandwidth_percentage_enable
    optional    boolean    body    Indicates whether to enable camera bandwidth percentage control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.options.camera_bandwidth_percentage_options.camera_bandwidth_percentage_value
    optional    integer    body    Camera bandwidth control value (%). The value ranges from 0 to 100. Default value: **30**
  --policy_group.policies.bandwidth.options.clipboard_bandwidth_percentage_enable
    optional    boolean    body    Indicates whether to enable clipboard bandwidth percentage control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.options.clipboard_bandwidth_percentage_options.clipboard_bandwidth_percentage_value
    optional    integer    body    Clipboard bandwidth control value (%). The value ranges from 0 to 100. Default value: **3**
  --policy_group.policies.bandwidth.options.com_bandwidth_percentage_enable
    optional    boolean    body    Indicates whether to enable serial port bandwidth percentage control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.options.com_bandwidth_percentage_options.com_bandwidth_percentage_value
    optional    integer    body    Serial port bandwidth control value (%). The value ranges from 0 to 100. Default value: **3**
  --policy_group.policies.bandwidth.options.display_bandwidth_percentage_enable
    optional    boolean    body    Indicates whether to enable display bandwidth percentage control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.options.display_bandwidth_percentage_options.display_bandwidth_percentage_value
    optional    integer    body    Display bandwidth control value (%). The value ranges from 0 to 100. Default value: **65**
  --policy_group.policies.bandwidth.options.file_redirection_bandwidth_percentage_enable
    optional    boolean    body    Indicates whether to enable file redirection bandwidth percentage control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.options.file_redirection_bandwidth_percentage_options.file_redirection_bandwidth_percentage_value
    optional    integer    body    File redirection bandwidth control value (%). The value ranges from 0 to 100. Default value: **30**
  --policy_group.policies.bandwidth.options.multimedia_bandwidth_percentage_enable
    optional    boolean    body    Indicates whether to enable multimedia bandwidth percentage control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.options.multimedia_bandwidth_percentage_options.multimedia_bandwidth_percentage_value
    optional    integer    body    Multimedia bandwidth control value (%). The value ranges from 0 to 100. Default value: **50**
  --policy_group.policies.bandwidth.options.pcsc_bandwidth_percentage_enable
    optional    boolean    body    Indicates whether to enable PCSC bandwidth percentage control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.options.pcsc_bandwidth_percentage_options.pcsc_bandwidth_percentage_value
    optional    integer    body    PCSC bandwidth control value (%). The value ranges from 0 to 100. Default value: **5**
  --policy_group.policies.bandwidth.options.printer_bandwidth_percentage_enable
    optional    boolean    body    Indicates whether to enable printer bandwidth percentage control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.options.printer_bandwidth_percentage_options.printer_bandwidth_percentage_value
    optional    integer    body    Printer bandwidth control value (%). The value ranges from 0 to 100. Default value: **5**
  --policy_group.policies.bandwidth.options.secure_channel_bandwidth_percentage_enable
    optional    boolean    body    Indicates whether to enable secure channel bandwidth percentage control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.options.secure_channel_bandwidth_percentage_options.secure_channel_bandwidth_percentage_value
    optional    integer    body    Secure channel bandwidth control value (%). The value ranges from 0 to 100. Default value: **30**
  --policy_group.policies.bandwidth.options.total_bandwidth_control_value
    optional    integer    body    Total bandwidth control value (kbit/s). The value ranges from 10000 to 1000000. Default value: **30000**
  --policy_group.policies.bandwidth.options.twain_bandwidth_percentage_enable
    optional    boolean    body    Indicates whether to enable TWAIN bandwidth percentage control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.options.twain_bandwidth_percentage_options.twain_bandwidth_percentage_value
    optional    integer    body    TWAIN bandwidth control value (%). The value ranges from 0 to 100. Default value: **15**
  --policy_group.policies.bandwidth.options.usb_bandwidth_percentage_enable
    optional    boolean    body    Indicates whether to enable USB bandwidth percentage control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.options.usb_bandwidth_percentage_options.usb_bandwidth_percentage_value
    optional    integer    body    USB bandwidth control value (%). The value ranges from 0 to 100. Default value: **100**
  --policy_group.policies.bandwidth.options.virtual_channel_bandwidth_percentage_enable
    optional    boolean    body    Indicates whether to enable virtual channel bandwidth percentage control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.options.virtual_channel_bandwidth_percentage_options.virtual_channel_bandwidth_percentage_value
    optional    integer    body    Virtual channel bandwidth control value (%). The value ranges from 0 to 100. Default value: **65**
  --policy_group.policies.bandwidth.pcsc_bandwidth_control_enable
    optional    boolean    body    Indicates whether to enable PCSC control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.pcsc_bandwidth_control_options.pcsc_bandwidth_control_value
    optional    integer    body    PCSC bandwidth control value (kbit/s). The value ranges from 1000 to 5000. Default value: **2000**
  --policy_group.policies.bandwidth.printer_bandwidth_control_enable
    optional    boolean    body    Indicates whether to enable printer bandwidth control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.printer_bandwidth_control_options.printer_bandwidth_control_value
    optional    integer    body    Printer bandwidth control value (kbit/s). The value ranges from 1000 to 5000. Default value: **2000**
  --policy_group.policies.bandwidth.secure_channel_bandwidth_control_enable
    optional    boolean    body    Indicates whether to enable secure channel bandwidth control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.secure_channel_bandwidth_control_options.secure_channel_bandwidth_control_value
    optional    integer    body    Secure channel bandwidth control value (kbit/s). The value ranges from 500 to 20000. Default value: **10000**
  --policy_group.policies.bandwidth.total_bandwidth_control_enable
    optional    boolean    body    Indicates whether to enable total bandwidth control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.twain_bandwidth_control_enable
    optional    boolean    body    Indicates whether to enable TWAIN bandwidth control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.twain_bandwidth_control_options.twain_bandwidth_control_value
    optional    integer    body    TWAIN bandwidth control value (kbit/s). The value ranges from 2000 to 10000. Default value: **5000**
  --policy_group.policies.bandwidth.usb_bandwidth_control_enable
    optional    boolean    body    Indicates whether to enable USB bandwidth control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.usb_bandwidth_control_options.usb_bandwidth_control_value
    optional    integer    body    USB bandwidth control value (kbit/s). The value ranges from 1000 to 30000. Default value: **30000**
  --policy_group.policies.bandwidth.virtual_channel_bandwidth_control_enable
    optional    boolean    body    Indicates whether to enable virtual channel bandwidth control. Options: **false**: no; **true**: yes.
  --policy_group.policies.bandwidth.virtual_channel_bandwidth_control_options.virtual_channel_bandwidth_control_value
    optional    integer    body    Virtual channel bandwidth control value (kbit/s). The value ranges from 500 to 20000. Default value: **20000**
  --policy_group.policies.client.automatic_reconnection_interval
    optional    integer    body    Automatic reconnection interval (s). The value ranges from 1 to 50. Default value: **5**
  --policy_group.policies.client.forbid_screen_capture
    optional    boolean    body    Indicates whether to enable the screen capture prevention policy. Options:
    **false**: no
    **true**: yes
  --policy_group.policies.client.session_persistence_time
    optional    integer    body    Session persistence time (s). The value ranges from 0 to 180. Default value: **180**
  --policy_group.policies.cloud_storage.cloud_storage_enable
    optional    boolean    body    Whether to enable cloud storage:
    **false**: disabled
    **true**: enabled
  --policy_group.policies.cloud_storage.options.cloud_storage_rule
    optional    string    body    Configuration item.
  --policy_group.policies.custom.custom_configuration1_enable
    optional    boolean    body    Indicates whether to enable custom policy configuration item 1. Options:
    **false**: no
    **true**: yes
  --policy_group.policies.custom.options.custom_configuration1_rule
    optional    string    body    Configuration item 1
  --policy_group.policies.custom.options.rail_transparent_config.select_policy
    optional    integer    body    Policy configuration principle.
  --policy_group.policies.custom.options.rail_transparent_config.transparent_list_custom
    optional    string    body    Configuration item.
  --policy_group.policies.display.change_resolution_vm
    optional    boolean    body    Indicates whether to enable computer resolution change. Options:
    **false**: no
    **true**: yes
  --policy_group.policies.display.display_level
    optional    string    body    Specifies the display level. Options:
    **LEVEL 1**
    **LEVEL 2**
    **LEVEL 3**
    **LEVEL 4** (default/recommended)
    **LEVEL 5**
  --policy_group.policies.display.driver_delegation_latency
    optional    integer    body    Driver delegation delay (*30 ms). The value ranges from 1 to 100. Default value: **80**
  --policy_group.policies.display.driver_delegation_mode_enable
    optional    boolean    body    Indicates whether to enable the driver hosting mode. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.display.options.color_enhancement_enable
    optional    boolean    body    Indicates whether to enable color enhancement in office scenarios. Options:
    **false**: no
    **true**: yes
  --policy_group.policies.display.options.deep_compression_options.deep_compression_level
    optional    string    body    Deep compression level. Options:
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
  --policy_group.policies.display.options.display_bandwidth
    optional    integer    body    Bandwidth (kbit/s). The value ranges from 256 to 25000. Default value: **20000**
  --policy_group.policies.display.options.encoding_preset
    optional    string    body    Encoding preset. Options:
    **Preset 1**
    **Preset 2**
    **Preset 3**
    **Preset 4**
    **Preset 5**
    **Preset 6**
    **Preset 7**
  --policy_group.policies.display.options.frame_rate
    optional    integer    body    Frame rate (FPS). The value ranges from 1 to 60. Default value: **25**
  --policy_group.policies.display.options.gop_size
    optional    integer    body    GOP size. The value ranges from 0 to 65535. Default value: **100**
  --policy_group.policies.display.options.lossless_compression_mode
    optional    string    body    Lossless compression mode. Options:
    **Basic Compression**
    **Deep Compression**
  --policy_group.policies.display.options.lossy_compression_quality
    optional    integer    body    Lossy compression quality. The value ranges from 20 to 100. Default value: **85**
  --policy_group.policies.display.options.min_image_cache
    optional    integer    body    Minimum capacity for image cache (MB). The value ranges from 0 to 300. Default value: **200**
  --policy_group.policies.display.options.peak_video_bit_rate
    optional    integer    body    Peak video bitrate (kbit/s). The value ranges from 256 to 100000. Default value: **18000**
  --policy_group.policies.display.options.quality_bandwidth_first
    optional    string    body    Quality/Bandwidth first. Options:
    **Quality First**: indicates basic compression.
    **Bandwidth First**: indicates deep compression.
  --policy_group.policies.display.options.smoothing_factor
    optional    integer    body    Lossy compression recognition threshold. The value ranges from 0 to 255. Default value: **60**
  --policy_group.policies.display.options.video_bit_rate_options.average_video_bit_rate
    optional    integer    body    Average video bitrate (kbit/s). The value ranges from 256 to 100000. Default value: **18000**
  --policy_group.policies.display.options.video_frame_rate
    optional    integer    body    Video frame rate (FPS). The value ranges from 1 to 60. Default value: **30**
  --policy_group.policies.display.options.video_quality_options.average_video_quality
    optional    integer    body    Average video quality. The value ranges from 5 to 59. Default value: **15**
  --policy_group.policies.display.options.video_quality_options.highest_video_quality
    optional    integer    body    Highest video quality. The value ranges from 1 to 59. Default value: **7**
  --policy_group.policies.display.options.video_quality_options.lowest_video_quality
    optional    integer    body    Lowest video quality. The value ranges from 5 to 69. Default value: **25**
  --policy_group.policies.display.rendering_acceleration_enable
    optional    boolean    body    Indicates whether to enable rendering acceleration. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.display.rendering_acceleration_options.gpu_color_optimization_enable
    optional    boolean    body    Indicates whether to enable GPU color optimization. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.display.rendering_acceleration_options.video_acceleration_enhancement_enable
    optional    boolean    body    Indicates whether to enable video acceleration enhancement configuration. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.display.rendering_acceleration_options.video_optimization_enable
    optional    boolean    body    Indicates whether to enable video scenario optimization. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.display.video_card_memory_size
    optional    integer    body    GPU card cache (MB). The value ranges from 0 to 64. Default value: **64**
  --policy_group.policies.display.video_latency
    optional    integer    body    Video Latency (*30 ms). The value ranges from 1 to 100. Default value: **80**
  --policy_group.policies.file_and_clipboard.bypass_in_remote_app_enable
    optional    boolean    body    Indicates whether to enable two-way bypass in the application aggregation scenario. Options:
    **false**: no
    **true**: yes
  --policy_group.policies.file_and_clipboard.clipboard_redirection
    optional    string    body    Specifies the clipboard redirection. Options:
    **DISABLED** (default)
    **SERVER_TO_CLIENT_ENABLED**: indicates that clipboard redirection from the server to the client is enabled.
    **CLIENT_TO_SERVER_ENABLED**: indicates that clipboard redirection from the client to the server is enabled.
    **TWO_WAY_ENABLED**: indicates that two-way clipboard redirection is enabled.
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_file_redirection_enable
    optional    boolean    body    Specifies whether to enable clipboard file redirection. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_cts
    optional    integer    body    Maximum number of characters for clipboard redirection from local devices to VMs.
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_cts_enable
    optional    boolean    body    Whether to limit the character length for clipboard redirection from local devices to VMs. Options:
    **false**: no
    **true**: yes
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_stc
    optional    integer    body    Whether to limit the character length for clipboard redirection from VMs to local devices.
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_stc_enable
    optional    boolean    body    Whether to limit the character length for clipboard redirection from VMs to local devices. Options:
    **false**: disabled
    **true**: enabled
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.file_clipboard_redirection
    optional    string    body    Clipboard file redirection. Options:
    **DISABLED** (default)
    **SERVER_TO_CLIENT_ENABLED**: indicates that clipboard redirection from the server to the client is enabled.
    **CLIENT_TO_SERVER_ENABLED**: indicates that clipboard redirection from the client to the server is enabled.
    **TWO_WAY_ENABLED**: indicates that two-way clipboard redirection is enabled.
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.rich_text_clipboard_redirection
    optional    string    body    Clipboard rich text redirection. Options:
    **DISABLED** (default)
    **SERVER_TO_CLIENT_ENABLED**: indicates that clipboard redirection from the server to the client is enabled.
    **CLIENT_TO_SERVER_ENABLED**: indicates that clipboard redirection from the client to the server is enabled.
    **TWO_WAY_ENABLED**: indicates that two-way clipboard redirection is enabled.
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.rich_text_redirection_enable
    optional    boolean    body    Indicates whether to enable clipboard rich text redirection. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.file_and_clipboard.fd_mobile_client_redir_enable
    optional    boolean    body    Specifies whether to enable mobile client file redirection. Options:
    **false**: no
    **true**: yes
  --policy_group.policies.file_and_clipboard.file_redirection.options.cd_rom_drive_enable
    optional    boolean    body    Indicates whether to enable the CD-ROM driver. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.file_and_clipboard.file_redirection.options.compression_switch_enable
    optional    boolean    body    Indicates whether to enable the compression function. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.file_and_clipboard.file_redirection.options.compression_switch_options.compression_threshold
    optional    integer    body    Compression threshold (byte). The value ranges from 0 to 10240. Default value: **512**
  --policy_group.policies.file_and_clipboard.file_redirection.options.compression_switch_options.minimum_compression_rate
    optional    integer    body    Minimum compression rate. The value ranges from 0 to 1000. Default value: **900**
  --policy_group.policies.file_and_clipboard.file_redirection.options.fixed_drive_enable
    optional    boolean    body    Indicates whether to enable fixed drives (such as local disks). Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.good_network_latency
    optional    integer    body    Good network latency threshold (ms). The value ranges from 1 to 1000. Default value: **30**
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.normal_network_latency
    optional    integer    body    Normal network latency threshold (ms). The value ranges from 1 to 1000. Default value: **70**
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.poor_network_latency
    optional    integer    body    Poor network latency threshold (ms). The value ranges from 1 to 1000. Default value: **100**
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.quick_increasing_step
    optional    integer    body    Quick increasing step (KB). The value ranges from 1 to 100. Default value: **20**
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.reducing_step
    optional    integer    body    Reducing step (KB). The value ranges from 1 to 100. Default value: **20**
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.slow_increasing_step
    optional    integer    body    Slow increasing step (KB). The value ranges from 1 to 100. Default value: **10**
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.start_speed
    optional    integer    body    Start speed (KB/s). The value ranges from 1 to 10240. Default value: **1024**
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_block_size
    optional    integer    body    Test block size (KB). The value ranges from 64 to 1024. Default value: **64**
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_time_gap
    optional    integer    body    Test time gap (ms). The value ranges from 1000 to 100000. Default value: **10000**
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_switch_enable
    optional    boolean    body    Indicates whether to enable the rate limit function. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_cdrom_drive_file_system_format
    optional    string    body    Linux CD-ROM driver file system format. Default value: **cd9660|iso9660|udf**
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_file_mount_path
    optional    string    body    Linux file system mount path. Default value: **\media|\Volumes|\swdb\mnt|\home|\storage|\tmp|\run\media**
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_enable
    optional    boolean    body    Indicates whether to enable the function of setting the file size in Linux. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_options.linux_file_size_supported_threshold
    optional    integer    body    File size threshold supported by Linux (Byte). The value ranges from 0 to 4096. Default value: **100**
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_fixed_drive_file_system_format
    optional    string    body    Linux fixed driver file system format.
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_network_drive_file_system_format
    optional    string    body    Linux network driver file system format. Default value: **smbfs|afpfs|cifs**
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_removable_drive_file_system_format
    optional    string    body    Linux removable driver file system format. Default value: **vfat|ntfs|msdos|fuseblk|sdcardfs|exfat|fuse.fdredir**
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_root_dir_list
    optional    string    body    Mount path of the Linux root directory. Default value: **\home**
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_root_mount_switch_enable
    optional    boolean    body    Indicates whether to enable root directory mount in Linux. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.file_and_clipboard.file_redirection.options.network_drive_enable
    optional    boolean    body    Indicates whether to enable the network driver. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.file_and_clipboard.file_redirection.options.path_separator
    optional    string    body    Path separator. Default value: **|**
  --policy_group.policies.file_and_clipboard.file_redirection.options.removable_drive_enable
    optional    boolean    body    Specifies whether to enable removable drives (such as USB flash drives). Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.file_and_clipboard.file_redirection.redirection_mode
    optional    string    body    File redirection. Options:
    **DISABLED** (default)
    **READ_ONLY**
    **READ_AND_WRITE**: indicates that files are readable and writable.
  --policy_group.policies.file_and_clipboard.file_redirection.redirection_send_file_options.read_write_speed
    optional    integer    body    Read write speed (kbit/s). The value ranges from 0 to 2147483647. Default value: **0**
  --policy_group.policies.file_and_clipboard.file_redirection.vm_send_file_client
    optional    boolean    body    Indicates whether to enable the function of sending files from the VM to the client. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.folder_redirection.folder_redirection_status
    optional    integer    body    Folder redirection status.
    **0**: disabled
    **1**: enabled
    **2**: not configured
  --policy_group.policies.folder_redirection.options.include_common_folders
    optional    integer    body    Folder option.
  --policy_group.policies.folder_redirection.options.relative_path
    optional    string    body    Location of the target folder.
  --policy_group.policies.folder_redirection.options.storage_paths
    optional    string    body    User storage path.
  --policy_group.policies.folder_redirection_v2.folder_redirection_v2_status
    optional    integer    body    Folder redirection status.
    0: disabled.
    1: enabled.
  --policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_exclusive_rights
    optional    integer    body    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  --policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_move_content_on_policy_removal
    optional    integer    body    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_move_contents
    optional    integer    body    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_redirection_type
    optional    integer    body    Folder redirection type.
    0: remote.
    1: local.
  --policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_relative_path
    optional    string    body    Location of the target folder.
  --policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_status
    optional    integer    body    Folder redirection status.
    0: not selected.
    1: selected.
  --policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_storage_path
    optional    string    body    User storage path for folder redirection (v2).
  --policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_exclusive_rights
    optional    integer    body    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  --policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_move_content_on_policy_removal
    optional    integer    body    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_move_contents
    optional    integer    body    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_redirection_type
    optional    integer    body    Folder redirection type.
    0: remote.
    1: local.
  --policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_relative_path
    optional    string    body    Location of the target folder.
  --policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_status
    optional    integer    body    Folder redirection status.
    0: not selected.
    1: selected.
  --policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_storage_path
    optional    string    body    User storage path for folder redirection (v2).
  --policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_exclusive_rights
    optional    integer    body    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  --policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_move_content_on_policy_removal
    optional    integer    body    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_move_contents
    optional    integer    body    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_redirection_type
    optional    integer    body    Folder redirection type.
    0: remote.
    1: local.
  --policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_relative_path
    optional    string    body    Location of the target folder.
  --policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_status
    optional    integer    body    Folder redirection status.
    0: not selected.
    1: selected.
  --policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_storage_path
    optional    string    body    User storage path for folder redirection (v2).
  --policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_exclusive_rights
    optional    integer    body    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  --policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_move_content_on_policy_removal
    optional    integer    body    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_move_contents
    optional    integer    body    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_redirection_type
    optional    integer    body    Folder redirection type.
    0: remote.
    1: local.
  --policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_relative_path
    optional    string    body    Location of the target folder.
  --policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_status
    optional    integer    body    Folder redirection status.
    0: not selected.
    1: selected.
  --policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_storage_path
    optional    string    body    User storage path for folder redirection (v2).
  --policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_exclusive_rights
    optional    integer    body    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  --policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_move_content_on_policy_removal
    optional    integer    body    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_move_contents
    optional    integer    body    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_redirection_type
    optional    integer    body    Folder redirection type.
    0: remote.
    1: local.
  --policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_relative_path
    optional    string    body    Location of the target folder.
  --policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_status
    optional    integer    body    Folder redirection status.
    0: not selected.
    1: selected.
  --policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_storage_path
    optional    string    body    User storage path for folder redirection (v2).
  --policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_exclusive_rights
    optional    integer    body    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  --policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_move_content_on_policy_removal
    optional    integer    body    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_move_contents
    optional    integer    body    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_redirection_type
    optional    integer    body    Folder redirection type.
    0: remote.
    1: local.
  --policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_relative_path
    optional    string    body    Location of the target folder.
  --policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_status
    optional    integer    body    Folder redirection status.
    0: not selected.
    1: selected.
  --policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_storage_path
    optional    string    body    User storage path for folder redirection (v2).
  --policy_group.policies.folder_redirection_v2.options.links_configurations.links_exclusive_rights
    optional    integer    body    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  --policy_group.policies.folder_redirection_v2.options.links_configurations.links_move_content_on_policy_removal
    optional    integer    body    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.links_configurations.links_move_contents
    optional    integer    body    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.links_configurations.links_redirection_type
    optional    integer    body    Folder redirection type.
    0: remote.
    1: local.
  --policy_group.policies.folder_redirection_v2.options.links_configurations.links_relative_path
    optional    string    body    Location of the target folder.
  --policy_group.policies.folder_redirection_v2.options.links_configurations.links_status
    optional    integer    body    Folder redirection status.
    0: not selected.
    1: selected.
  --policy_group.policies.folder_redirection_v2.options.links_configurations.links_storage_path
    optional    string    body    User storage path for folder redirection (v2).
  --policy_group.policies.folder_redirection_v2.options.music_configurations.music_exclusive_rights
    optional    integer    body    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  --policy_group.policies.folder_redirection_v2.options.music_configurations.music_move_content_on_policy_removal
    optional    integer    body    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.music_configurations.music_move_contents
    optional    integer    body    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.music_configurations.music_redirection_type
    optional    integer    body    Folder redirection type.
    0: remote.
    1: local.
  --policy_group.policies.folder_redirection_v2.options.music_configurations.music_relative_path
    optional    string    body    Location of the target folder.
  --policy_group.policies.folder_redirection_v2.options.music_configurations.music_status
    optional    integer    body    Folder redirection status.
    0: not selected.
    1: selected.
  --policy_group.policies.folder_redirection_v2.options.music_configurations.music_storage_path
    optional    string    body    User storage path for folder redirection (v2).
  --policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_exclusive_rights
    optional    integer    body    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  --policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_move_content_on_policy_removal
    optional    integer    body    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_move_contents
    optional    integer    body    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_redirection_type
    optional    integer    body    Folder redirection type.
    0: remote.
    1: local.
  --policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_relative_path
    optional    string    body    Location of the target folder.
  --policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_status
    optional    integer    body    Folder redirection status.
    0: not selected.
    1: selected.
  --policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_storage_path
    optional    string    body    User storage path for folder redirection (v2).
  --policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_exclusive_rights
    optional    integer    body    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  --policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_move_content_on_policy_removal
    optional    integer    body    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_move_contents
    optional    integer    body    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_redirection_type
    optional    integer    body    Folder redirection type.
    0: remote.
    1: local.
  --policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_relative_path
    optional    string    body    Location of the target folder.
  --policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_status
    optional    integer    body    Folder redirection status.
    0: not selected.
    1: selected.
  --policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_storage_path
    optional    string    body    User storage path for folder redirection (v2).
  --policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_exclusive_rights
    optional    integer    body    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  --policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_move_content_on_policy_removal
    optional    integer    body    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_move_contents
    optional    integer    body    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_redirection_type
    optional    integer    body    Folder redirection type.
    0: remote.
    1: local.
  --policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_relative_path
    optional    string    body    Location of the target folder.
  --policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_status
    optional    integer    body    Folder redirection status.
    0: not selected.
    1: selected.
  --policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_storage_path
    optional    string    body    User storage path for folder redirection (v2).
  --policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_exclusive_rights
    optional    integer    body    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  --policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_move_content_on_policy_removal
    optional    integer    body    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_move_contents
    optional    integer    body    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_redirection_type
    optional    integer    body    Folder redirection type.
    0: remote.
    1: local.
  --policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_relative_path
    optional    string    body    Location of the target folder.
  --policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_status
    optional    integer    body    Folder redirection status.
    0: not selected.
    1: selected.
  --policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_storage_path
    optional    string    body    User storage path for folder redirection (v2).
  --policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_exclusive_rights
    optional    integer    body    Whether to enable the exclusive control permission of a user on the folder.
    0: disabled.
    1: enabled.
  --policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_move_content_on_policy_removal
    optional    integer    body    Whether to move the content back to the local user profile location when the policy is disabled or deleted.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_move_contents
    optional    integer    body    Whether to move the existing content to the new location when the folder redirection policy is enabled.
    0: no.
    1: yes.
  --policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_redirection_type
    optional    integer    body    Folder redirection type.
    0: remote.
    1: local.
  --policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_relative_path
    optional    string    body    Location of the target folder.
  --policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_status
    optional    integer    body    Folder redirection status.
    0: not selected.
    1: selected.
  --policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_storage_path
    optional    string    body    User storage path for folder redirection (v2).
  --policy_group.policies.keyboard_mouse.external_cursor_feedback
    optional    boolean    body    Indicates whether to enable VM external cursor feedback. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.keyboard_mouse.mouse_feedback
    optional    string    body    VM mouse feedback. Options:
    **SELFADAPTION**: self-adaptive mouse feedback
    **FORCE**: forcible mouse feedback
    **CLOSE** mouse feedback disabled
  --policy_group.policies.keyboard_mouse.mouse_simulation_mode
    optional    string    body    VM mouse simulation mode. Options:
    **ABSOLUTE_POSITION**: absolute position simulation
    **RELATIVE_POSITION**: relative position simulation
  --policy_group.policies.peripherals.device_redirection.camera_redirection.options.camera_compression_method
    optional    string    body    Camera data compression method. The value is **H.264**.
  --policy_group.policies.peripherals.device_redirection.camera_redirection.options.camera_frame_rate
    optional    integer    body    Camera frame rate (FPS). The value ranges from 1 to 30. Default value: **15**
  --policy_group.policies.peripherals.device_redirection.camera_redirection.options.camera_max_heigth
    optional    integer    body    Camera maximum height (pixel). The value ranges from 1 to 9999. Default value: **3000**
  --policy_group.policies.peripherals.device_redirection.camera_redirection.options.camera_max_width
    optional    integer    body    Camera maximum width (pixel). The value ranges from 1 to 9999. Default value: **3000**
  --policy_group.policies.peripherals.device_redirection.camera_redirection.video_compress_enable
    optional    boolean    body    Indicates whether to enable camera redirection. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.peripherals.device_redirection.image_compression_level
    optional    string    body    Image compression level. Options:
    **none**: no compression
    **low**: highest speed
    **medium**: medium speed
    **high**: lowest speed
    **lossless**
    **low-loss**
    **medium-loss**
    **high-loss**
  --policy_group.policies.peripherals.device_redirection.printer_redirection.options.sync_client_default_printer_enable
    optional    boolean    body    Specifies whether to enable the synchronization of the default client printer. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.peripherals.device_redirection.printer_redirection.options.universal_printer_driver
    optional    string    body    Universal printer driver. Options:- **Default**: Universal Printing for Linux- **PS**: HDP XPSDrv Driver for windows- **HDP XPSDrv Driver**- **Universal Printing PCL 5**- **Universal Printing PCL 6**- **Universal Printing PS**
  --policy_group.policies.peripherals.device_redirection.printer_redirection.printer_enable
    optional    boolean    body    Specifies whether to enable printer redirection. Options:
    - **false**: no;
    **true**: yes;
  --policy_group.policies.peripherals.device_redirection.session_printer.options.session_printer_customization_policy
    optional    string    body    Session printer custom policy
  --policy_group.policies.peripherals.device_redirection.session_printer.session_printer_enable
    optional    boolean    body    Indicates whether to enable session printer. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.peripherals.device_redirection.twain_redirection_enable
    optional    boolean    body    Indicates whether to enable TWAIN device redirection. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.peripherals.serial_port_redirection.options.auto_connect_enable
    optional    boolean    body    Indicates whether to enable automatic connection to client serial ports. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.peripherals.serial_port_redirection.serial_port_enable
    optional    boolean    body    Specifies whether to enable serial port redirection. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.peripherals.usb_device_common.common_options.remove_smart_card_disconnect_enable
    optional    boolean    body    Indicates whether to enable smartcard removal to log out of user sessions. Options:
    **false**: no;
    **true**: yes.
  --policy_group.policies.peripherals.usb_device_common.pcsc_smart_card_enable
    optional    string    body    Indicates whether to enable PC/SC smartcard redirection. Options:
    **Enable**
    **Closed**
    **Disable**
  --policy_group.policies.peripherals.usb_port_redirection.options.network_devices_enable
    optional    boolean    body    Indicates whether to enable network devices, such as a wireless NIC. Options:
    - **false**: no;
    - **true**: yes.
  --policy_group.policies.peripherals.usb_port_redirection.options.other_usb_devices_enable
    optional    boolean    body    Indicates whether to enable the redirection of other USB devices. Options:
    - **false**: no;
    - **true**: yes.
  --policy_group.policies.peripherals.usb_port_redirection.options.usb_image_enable
    optional    boolean    body    Indicates whether to enable image devices, such as a scanner. Options:
    - **false**: no;
    - **true**: yes.
  --policy_group.policies.peripherals.usb_port_redirection.options.usb_printer_enable
    optional    boolean    body    Indicates whether to enable print devices, such as a printer. Options:
    - **false**: no;
    - **true**: yes.
  --policy_group.policies.peripherals.usb_port_redirection.options.usb_redirection_customization_policy
    optional    string    body    Customized USB port redirection policy
  --policy_group.policies.peripherals.usb_port_redirection.options.usb_redirection_mode
    optional    string    body    USB redirection mode. Options:
    - **Classical mode**
    - **Common mode**
  --policy_group.policies.peripherals.usb_port_redirection.options.usb_smart_card_enable
    optional    boolean    body    Indicates whether to enable smartcard devices, such as USB keys. Options:
    - **false**: no;
    - **true**: yes.
  --policy_group.policies.peripherals.usb_port_redirection.options.usb_storage_enable
    optional    boolean    body    Indicates whether to enable storage devices, such as USB flash drives. Options:
    - **false**: no;
    - **true**: yes.
  --policy_group.policies.peripherals.usb_port_redirection.options.usb_video_enable
    optional    boolean    body    Indicates whether to enable video devices, such as cameras. Options:
    - **false**: no;
    - **true**: yes.
  --policy_group.policies.peripherals.usb_port_redirection.options.wireless_devices_enable
    optional    boolean    body    Indicates whether to enable wireless connections, such as Bluetooth. Options:
    - **false**: no;
    - **true**: yes.
  --policy_group.policies.peripherals.usb_port_redirection.usb_enable
    optional    boolean    body    Indicates whether to enable USB port redirection. Options:
    - **false**: no
    **true**: yes
  --policy_group.policies.session.sbc.sbc_automatic_disconnection
    optional    string    body    Connection policy.
    - **DISABLED**
    - **AUTO_DISCONNECT**
    - **AUTO_LOCK**: auto screen lock
  --policy_group.policies.session.sbc.sbc_automatic_disconnection_options.auto_logout_options.sbc_logout_waiting_time
    optional    integer    body    Disconnection waiting time (minute)
  --policy_group.policies.session.sbc.sbc_automatic_disconnection_options.disconnection_waiting_time
    optional    integer    body    Waiting time (minute)
  --policy_group.policies.session.sbc.sbc_automatic_disconnection_options.sbc_auto_logout
    optional    boolean    body    Indicates whether to enable automatic logout. Options: **false**: yes **true**: no
  --policy_group.policies.url_redirection.options.url_exclude_list
    optional    string    body    URLs that are rejected for redirection.
  --policy_group.policies.url_redirection.options.url_include_list
    optional    string    body    URLs that are allowed for redirection.
  --policy_group.policies.url_redirection.url_redirection_enable
    optional    boolean    body    URL redirection status.
    **false**: disabled
    **true**: enabled
  --policy_group.policies.user_profile.options.redir_exclude_common_folders
    optional    string    body    Excludes common folders.
  --policy_group.policies.user_profile.options.redir_exclude_copy0s
    optional    string    body    Prohibits custom folders/**copy base** = **0**, **copy back** = **0**.
  --policy_group.policies.user_profile.options.redir_exclude_copy1s
    optional    string    body    Prohibits custom folders/**copy base** = **0**, **copy back** = **1**.
  --policy_group.policies.user_profile.options.redir_exclude_copy2s
    optional    string    body    Prohibits custom folders/**copy base** = **1**, **copy back** = **0**.
  --policy_group.policies.user_profile.options.redir_exclude_copy3s
    optional    string    body    Prohibits custom folders/**copy base** = **1**, **copy back** = **1**.
  --policy_group.policies.user_profile.options.redir_exclude_includes
    optional    string    body    Allows for customized folders.
  --policy_group.policies.user_profile.options.user_profile_rule
    optional    string    body    Configuration item.
  --policy_group.policies.user_profile.user_profile_enable
    optional    boolean    body    Whether to enable profile roaming.
    **false**: disabled
    **true**: enabled
  --policy_group.policies.user_profile_management.options.profiles.vhd_write_back
    optional    string    body    VHD session write-back status.
    **0**: disabled
    **1**: enabled
    **2**: not configured
  --policy_group.policies.user_profile_management.upm_status
    optional    integer    body    User configuration status.
    **0**: disabled
    **1**: enabled
    **2**: not configured
  --policy_group.policies.virtual_channel.options.custom_virtual_channel_name
    optional    string    body    Custom virtual channel name
  --policy_group.policies.virtual_channel.options.third_party_plugin_name
    optional    string    body    Third-party plug-in name
  --policy_group.policies.virtual_channel.options.virtual_channel_plugin_details
    optional    string    body    Virtual channel plug-in details (Base64)
  --policy_group.policies.virtual_channel.virtual_channel_control_enable
    optional    boolean    body    Indicates whether to enable virtual channel policy control. Options: **false**: no; **true**: yes.
  --policy_group.priority
    optional    integer    body    Priority
  --policy_group.targets.[N].target_id
    optional    string    body    Object ID
  --policy_group.targets.[N].target_name
    optional    string    body    Object name
  --policy_group.targets.[N].target_type
    optional    string    body    Object type. Options:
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp UpdatePolicyGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UpdatePolicyGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "policy_group": {
      "description": "string",
      "policies": {
        "audio": {
          "audio_redirection_enable": true,
          "play_classification": "LossLess",
          "play_redirection_enable": true,
          "record_classification": "LossLess",
          "record_redirection_enable": true
        },
        "bandwidth": {
          "camera_bandwidth_control_enable": true,
          "camera_bandwidth_control_options": {
            "camera_bandwidth_control_value": 0
          },
          "clipboard_bandwidth_control_enable": true,
          "clipboard_bandwidth_control_options": {
            "clipboard_bandwidth_control_value": 0
          },
          "com_bandwidth_control_enable": true,
          "com_bandwidth_control_options": {
            "com_bandwidth_control_value": 0
          },
          "display_bandwidth_control_enable": true,
          "display_bandwidth_control_options": {
            "display_bandwidth_control_value": 0
          },
          "file_redirection_bandwidth_control_enable": true,
          "file_redirection_bandwidth_control_options": {
            "file_redirection_bandwidth_control_value": 0
          },
          "intelligent_data_transport_flag": "DISABLE",
          "multimedia_bandwidth_control_enable": true,
          "multimedia_bandwidth_control_options": {
            "multimedia_bandwidth_control_value": 0
          },
          "options": {
            "camera_bandwidth_percentage_enable": true,
            "camera_bandwidth_percentage_options": {
              "camera_bandwidth_percentage_value": 0
            },
            "clipboard_bandwidth_percentage_enable": true,
            "clipboard_bandwidth_percentage_options": {
              "clipboard_bandwidth_percentage_value": 0
            },
            "com_bandwidth_percentage_enable": true,
            "com_bandwidth_percentage_options": {
              "com_bandwidth_percentage_value": 0
            },
            "display_bandwidth_percentage_enable": true,
            "display_bandwidth_percentage_options": {
              "display_bandwidth_percentage_value": 0
            },
            "file_redirection_bandwidth_percentage_enable": true,
            "file_redirection_bandwidth_percentage_options": {
              "file_redirection_bandwidth_percentage_value": 0
            },
            "multimedia_bandwidth_percentage_enable": true,
            "multimedia_bandwidth_percentage_options": {
              "multimedia_bandwidth_percentage_value": 0
            },
            "pcsc_bandwidth_percentage_enable": true,
            "pcsc_bandwidth_percentage_options": {
              "pcsc_bandwidth_percentage_value": 0
            },
            "printer_bandwidth_percentage_enable": true,
            "printer_bandwidth_percentage_options": {
              "printer_bandwidth_percentage_value": 0
            },
            "secure_channel_bandwidth_percentage_enable": true,
            "secure_channel_bandwidth_percentage_options": {
              "secure_channel_bandwidth_percentage_value": 0
            },
            "total_bandwidth_control_value": 0,
            "twain_bandwidth_percentage_enable": true,
            "twain_bandwidth_percentage_options": {
              "twain_bandwidth_percentage_value": 0
            },
            "usb_bandwidth_percentage_enable": true,
            "usb_bandwidth_percentage_options": {
              "usb_bandwidth_percentage_value": 0
            },
            "virtual_channel_bandwidth_percentage_enable": true,
            "virtual_channel_bandwidth_percentage_options": {
              "virtual_channel_bandwidth_percentage_value": 0
            }
          },
          "pcsc_bandwidth_control_enable": true,
          "pcsc_bandwidth_control_options": {
            "pcsc_bandwidth_control_value": 0
          },
          "printer_bandwidth_control_enable": true,
          "printer_bandwidth_control_options": {
            "printer_bandwidth_control_value": 0
          },
          "secure_channel_bandwidth_control_enable": true,
          "secure_channel_bandwidth_control_options": {
            "secure_channel_bandwidth_control_value": 0
          },
          "total_bandwidth_control_enable": true,
          "twain_bandwidth_control_enable": true,
          "twain_bandwidth_control_options": {
            "twain_bandwidth_control_value": 0
          },
          "usb_bandwidth_control_enable": true,
          "usb_bandwidth_control_options": {
            "usb_bandwidth_control_value": 0
          },
          "virtual_channel_bandwidth_control_enable": true,
          "virtual_channel_bandwidth_control_options": {
            "virtual_channel_bandwidth_control_value": 0
          }
        },
        "client": {
          "automatic_reconnection_interval": 0,
          "forbid_screen_capture": true,
          "session_persistence_time": 0
        },
        "cloud_storage": {
          "cloud_storage_enable": true,
          "options": {
            "cloud_storage_rule": "string"
          }
        },
        "custom": {
          "custom_configuration1_enable": true,
          "options": {
            "custom_configuration1_rule": "string",
            "rail_transparent_config": {
              "select_policy": 0,
              "transparent_list_custom": "string"
            }
          }
        },
        "display": {
          "change_resolution_vm": true,
          "display_level": "LEVEL1",
          "driver_delegation_latency": 0,
          "driver_delegation_mode_enable": true,
          "options": {
            "color_enhancement_enable": true,
            "deep_compression_options": {
              "deep_compression_level": "Compression grade 0"
            },
            "display_bandwidth": 0,
            "encoding_preset": "Preset 1",
            "frame_rate": 0,
            "gop_size": 0,
            "lossless_compression_mode": "Basic Compression",
            "lossy_compression_quality": 0,
            "min_image_cache": 0,
            "peak_video_bit_rate": 0,
            "quality_bandwidth_first": "Quality First",
            "smoothing_factor": 0,
            "video_bit_rate_options": {
              "average_video_bit_rate": 0
            },
            "video_frame_rate": 0,
            "video_quality_options": {
              "average_video_quality": 0,
              "highest_video_quality": 0,
              "lowest_video_quality": 0
            }
          },
          "rendering_acceleration_enable": true,
          "rendering_acceleration_options": {
            "gpu_color_optimization_enable": true,
            "video_acceleration_enhancement_enable": true,
            "video_optimization_enable": true
          },
          "video_card_memory_size": 0,
          "video_latency": 0
        },
        "file_and_clipboard": {
          "bypass_in_remote_app_enable": true,
          "clipboard_redirection": "DISABLED",
          "clipboard_redirection_options": {
            "clipboard_file_redirection_enable": true,
            "clipboard_length_limit_cts": 0,
            "clipboard_length_limit_cts_enable": true,
            "clipboard_length_limit_stc": 0,
            "clipboard_length_limit_stc_enable": true,
            "file_clipboard_redirection": "DISABLED",
            "rich_text_clipboard_redirection": "DISABLED",
            "rich_text_redirection_enable": true
          },
          "fd_mobile_client_redir_enable": true,
          "file_redirection": {
            "options": {
              "cd_rom_drive_enable": true,
              "compression_switch_enable": true,
              "compression_switch_options": {
                "compression_threshold": 0,
                "minimum_compression_rate": 0
              },
              "fixed_drive_enable": true,
              "fluid_control_options": {
                "good_network_latency": 0,
                "normal_network_latency": 0,
                "poor_network_latency": 0,
                "quick_increasing_step": 0,
                "reducing_step": 0,
                "slow_increasing_step": 0,
                "start_speed": 0,
                "test_block_size": 0,
                "test_time_gap": 0
              },
              "fluid_control_switch_enable": true,
              "linux_cdrom_drive_file_system_format": "string",
              "linux_file_mount_path": "string",
              "linux_file_size_supported_enable": true,
              "linux_file_size_supported_options": {
                "linux_file_size_supported_threshold": 0
              },
              "linux_fixed_drive_file_system_format": "string",
              "linux_network_drive_file_system_format": "string",
              "linux_removable_drive_file_system_format": "string",
              "linux_root_dir_list": "string",
              "linux_root_mount_switch_enable": true,
              "network_drive_enable": true,
              "path_separator": "string",
              "removable_drive_enable": true
            },
            "redirection_mode": "DISABLED",
            "redirection_send_file_options": {
              "read_write_speed": 0
            },
            "vm_send_file_client": true
          }
        },
        "folder_redirection": {
          "folder_redirection_status": 1,
          "options": {
            "include_common_folders": 0,
            "relative_path": "string",
            "storage_paths": "string"
          }
        },
        "folder_redirection_v2": {
          "folder_redirection_v2_status": 1,
          "options": {
            "app_data_roaming_configurations": {
              "app_data_roaming_exclusive_rights": 1,
              "app_data_roaming_move_content_on_policy_removal": 1,
              "app_data_roaming_move_contents": 1,
              "app_data_roaming_redirection_type": 1,
              "app_data_roaming_relative_path": "string",
              "app_data_roaming_status": 1,
              "app_data_roaming_storage_path": "string"
            },
            "contacts_configurations": {
              "contacts_exclusive_rights": 1,
              "contacts_move_content_on_policy_removal": 1,
              "contacts_move_contents": 1,
              "contacts_redirection_type": 1,
              "contacts_relative_path": "string",
              "contacts_status": 1,
              "contacts_storage_path": "string"
            },
            "desktop_configurations": {
              "desktop_exclusive_rights": 1,
              "desktop_move_content_on_policy_removal": 1,
              "desktop_move_contents": 1,
              "desktop_redirection_type": 1,
              "desktop_relative_path": "string",
              "desktop_status": 1,
              "desktop_storage_path": "string"
            },
            "documents_configurations": {
              "documents_exclusive_rights": 1,
              "documents_move_content_on_policy_removal": 1,
              "documents_move_contents": 1,
              "documents_redirection_type": 1,
              "documents_relative_path": "string",
              "documents_status": 1,
              "documents_storage_path": "string"
            },
            "downloads_configurations": {
              "downloads_exclusive_rights": 1,
              "downloads_move_content_on_policy_removal": 1,
              "downloads_move_contents": 1,
              "downloads_redirection_type": 1,
              "downloads_relative_path": "string",
              "downloads_status": 1,
              "downloads_storage_path": "string"
            },
            "favorites_configurations": {
              "favorites_exclusive_rights": 1,
              "favorites_move_content_on_policy_removal": 1,
              "favorites_move_contents": 1,
              "favorites_redirection_type": 1,
              "favorites_relative_path": "string",
              "favorites_status": 1,
              "favorites_storage_path": "string"
            },
            "links_configurations": {
              "links_exclusive_rights": 1,
              "links_move_content_on_policy_removal": 1,
              "links_move_contents": 1,
              "links_redirection_type": 1,
              "links_relative_path": "string",
              "links_status": 1,
              "links_storage_path": "string"
            },
            "music_configurations": {
              "music_exclusive_rights": 1,
              "music_move_content_on_policy_removal": 1,
              "music_move_contents": 1,
              "music_redirection_type": 1,
              "music_relative_path": "string",
              "music_status": 1,
              "music_storage_path": "string"
            },
            "pictures_configurations": {
              "pictures_exclusive_rights": 1,
              "pictures_move_content_on_policy_removal": 1,
              "pictures_move_contents": 1,
              "pictures_redirection_type": 1,
              "pictures_relative_path": "string",
              "pictures_status": 1,
              "pictures_storage_path": "string"
            },
            "saved_games_configurations": {
              "saved_games_exclusive_rights": 1,
              "saved_games_move_content_on_policy_removal": 1,
              "saved_games_move_contents": 1,
              "saved_games_redirection_type": 1,
              "saved_games_relative_path": "string",
              "saved_games_status": 1,
              "saved_games_storage_path": "string"
            },
            "searches_configurations": {
              "searches_exclusive_rights": 1,
              "searches_move_content_on_policy_removal": 1,
              "searches_move_contents": 1,
              "searches_redirection_type": 1,
              "searches_relative_path": "string",
              "searches_status": 1,
              "searches_storage_path": "string"
            },
            "start_menu_configurations": {
              "start_menu_exclusive_rights": 1,
              "start_menu_move_content_on_policy_removal": 1,
              "start_menu_move_contents": 1,
              "start_menu_redirection_type": 1,
              "start_menu_relative_path": "string",
              "start_menu_status": 1,
              "start_menu_storage_path": "string"
            },
            "videos_configurations": {
              "videos_exclusive_rights": 1,
              "videos_move_content_on_policy_removal": 1,
              "videos_move_contents": 1,
              "videos_redirection_type": 1,
              "videos_relative_path": "string",
              "videos_status": 1,
              "videos_storage_path": "string"
            }
          }
        },
        "keyboard_mouse": {
          "external_cursor_feedback": true,
          "mouse_feedback": "SELFADAPTION",
          "mouse_simulation_mode": "ABSOLUTE_POSITION"
        },
        "peripherals": {
          "device_redirection": {
            "camera_redirection": {
              "options": {
                "camera_compression_method": "string",
                "camera_frame_rate": 0,
                "camera_max_heigth": 0,
                "camera_max_width": 0
              },
              "video_compress_enable": true
            },
            "image_compression_level": "none",
            "printer_redirection": {
              "options": {
                "sync_client_default_printer_enable": true,
                "universal_printer_driver": "Default"
              },
              "printer_enable": true
            },
            "session_printer": {
              "options": {
                "session_printer_customization_policy": "string"
              },
              "session_printer_enable": true
            },
            "twain_redirection_enable": true
          },
          "serial_port_redirection": {
            "options": {
              "auto_connect_enable": true
            },
            "serial_port_enable": true
          },
          "usb_device_common": {
            "common_options": {
              "remove_smart_card_disconnect_enable": true
            },
            "pcsc_smart_card_enable": "Enable"
          },
          "usb_port_redirection": {
            "options": {
              "network_devices_enable": true,
              "other_usb_devices_enable": true,
              "usb_image_enable": true,
              "usb_printer_enable": true,
              "usb_redirection_customization_policy": "string",
              "usb_redirection_mode": "Classical mode",
              "usb_smart_card_enable": true,
              "usb_storage_enable": true,
              "usb_video_enable": true,
              "wireless_devices_enable": true
            },
            "usb_enable": true
          }
        },
        "session": {
          "sbc": {
            "sbc_automatic_disconnection": "DISABLED",
            "sbc_automatic_disconnection_options": {
              "auto_logout_options": {
                "sbc_logout_waiting_time": 0
              },
              "disconnection_waiting_time": 0,
              "sbc_auto_logout": true
            }
          }
        },
        "url_redirection": {
          "options": {
            "url_exclude_list": "string",
            "url_include_list": "string"
          },
          "url_redirection_enable": true
        },
        "user_profile": {
          "options": {
            "redir_exclude_common_folders": "string",
            "redir_exclude_copy0s": "string",
            "redir_exclude_copy1s": "string",
            "redir_exclude_copy2s": "string",
            "redir_exclude_copy3s": "string",
            "redir_exclude_includes": "string",
            "user_profile_rule": "string"
          },
          "user_profile_enable": true
        },
        "user_profile_management": {
          "options": {
            "profiles": {
              "vhd_write_back": "{value:0,status:1}"
            }
          },
          "upm_status": 1
        },
        "virtual_channel": {
          "options": {
            "custom_virtual_channel_name": "string",
            "third_party_plugin_name": "string",
            "virtual_channel_plugin_details": "string"
          },
          "virtual_channel_control_enable": true
        }
      },
      "policy_group_name": "string",
      "priority": 0,
      "targets": [
        {
          "target_id": "574141368704696320",
          "target_name": "updatePolicy_20230601144442564522",
          "target_type": "USER"
        }
      ]
    }
  },
  "path": {
    "policy_group_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp UpdatePolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Primary key of the modified policy
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "2c9080c97f310b73017f3f9501070043"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
