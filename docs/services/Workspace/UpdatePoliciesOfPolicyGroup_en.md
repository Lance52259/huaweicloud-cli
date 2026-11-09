# UpdatePoliciesOfPolicyGroup

Modifies some or all policy items of a policy group.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/policy-groups/{{policy_group_id}}/policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_group_id
    required    string    path    Policy group ID.
  --policies.audio.audio_redirection_enable
    optional    boolean    body    Whether to enable audio redirection. Options:
    **false**: disable;
    **true**: enable
  --policies.audio.audio_transmission_mode
    optional    string    body    Audio transmission mode. Options:
    **Reliable Transmission**
    **Real Time Transmission**
  --policies.audio.play_agc
    optional    string    body    Playback AGC. Options: Disabled. Enabled: The value ranges from 4,000 to 32,000. From 10,000 on, the interval between two adjacent values is 1,000 in ascending order, for example, 4,000, 6,000, 8,000, 10,000, 11,000, 12,000 and 13,000.
  --policies.audio.play_amplitude_threshold
    optional    string    body    Playback amplitude threshold. The values can be: 2,048, 4,096, 5,120, 6,144, 7,168, 8,192.
  --policies.audio.play_classification
    optional    string    body    Playback scenario. Options:
    **Lossless**
    **Speech Call**
    **Music Play**
    **Automatic Identification**
  --policies.audio.play_crc
    optional    string    body    Playback CRC. Options:
    **Disable CRC**
    **Enable CRC**
  --policies.audio.play_delay_threshold
    optional    string    body    Playback delay threshold. The value ranges from 160 to 2,500. The values less than 400 are in ascending order with an interval of 40, and the values between 400 and 1,000 are in ascending order with an interval of 50. For example, the values can be as follows: 2,500, 2,000, 1,800, 1,500, 1,200, 1,000, 950, 900, 850.
  --policies.audio.play_denoising
    optional    string    body    Playback denoising. Options:
    Disabled.
    Enabled: The value ranges from –100 to –5, and the interval between two adjacent values is 5 in ascending order, for example, –100, –95, –90, and –85.
  --policies.audio.play_device_mode
    optional    string    body    Playback device mode. Options:
    **Play Device In Shared Mode**
    **Play Device In Exclusive Mode**
  --policies.audio.play_prefill_data
    optional    string    body    Playback prefill data. Options: **Do Not Prefill Data**; **Prefill Data**: The value ranges from 50 to 2,000. The values less than 250 are in an ascending order with an interval of 50, and the values between 250 and 500 are in an ascending order with an interval of 100. For example, the values can be as follows: 2,000, 1,500, 1,000, 500, 400, 300, 250.
  --policies.audio.play_quality
    optional    string    body    Playback quality. Options:
    **Low**
    **Middle**: medium
    **High**
  --policies.audio.play_redirection_enable
    optional    boolean    body    Whether to enable playback redirection. Options:
    **false**: disable;
    **true**: enable
  --policies.audio.play_volume
    optional    string    body    Playback volume.
    If this parameter is not specified, the value is **Do Not Set Volume**.
    Volume setting. The value ranges from 10 to 100, and the interval between two adjacent values is 5 in ascending order, for example, 10, 15, 20, and 25.
  --policies.audio.play_volume_ratio
    optional    string    body    Playback volume ratio. Options:
    If this parameter is not specified, the value is **Do Not Set Volume Ratio**.
    **Low**
    **Middle**: medium
    **High**
  --policies.audio.record_agc
    optional    string    body    Recording AGC. Options: Disabled. Enabled: The value ranges from 4,000 to 32,000. From 10,000 on, the interval between two adjacent values is 1,000 in ascending order, for example, 4,000, 6,000, 8,000, 10,000, 11,000, 12,000 and 13,000.
  --policies.audio.record_amplitude_threshold
    optional    string    body    Recording amplitude threshold. The values can be: 2,048, 4,096, 5,120, 6,144, 7,168, 8,192.
  --policies.audio.record_classification
    optional    string    body    Recording scenario. Options:
    **Lossless**
    **Speech Call**
    **Music Record**
    **Automatic Identification**
  --policies.audio.record_crc
    optional    string    body    Recording CRC. Options:
    **Disable CRC**
    **Enable CRC**
  --policies.audio.record_delay_threshold
    optional    string    body    Recording delay threshold. The value ranges from 160 to 2,500. The values less than 400 are in ascending order with an interval of 40, and the values between 400 and 1,000 are in ascending order with an interval of 50. For example, the values can be as follows: 2,500, 2,000, 1,800, 1,500, 1,200, 1,000, 950, 900, 850.
  --policies.audio.record_denoising
    optional    string    body    Recording denoising. Options:
    Disabled.
    Enabled: The value ranges from –100 to –5, and the interval between two adjacent values is 5 in ascending order, for example, –100, –95, –90, and –85.
  --policies.audio.record_device_mode
    optional    string    body    Recording device mode. Options:
    **Record Device In Shared Mode**
    **Record Device In Exclusive Mode**
  --policies.audio.record_quality
    optional    string    body    Recording quality. Options:
    **Low**
    **Middle**: medium
    **High**
  --policies.audio.record_redirection_enable
    optional    boolean    body    Whether to enable recording redirection. Options:
    **false**: disable;
    **true**: enable
  --policies.audio.record_volume
    optional    string    body    Recording volume.
    If this parameter is not specified, the value is **Do Not Set Volume**.
    Volume setting. The value ranges from 10 to 100, and the interval between two adjacent values is 5 in ascending order, for example, 10, 15, 20, and 25.
  --policies.audio.record_volume_ratio
    optional    string    body    Recording volume ratio. Options:
    If this parameter is not specified, the value is **Do Not Set Volume Ratio**.
    **Low**
    **Middle**: medium
    **High**
  --policies.client.autoclose_monitor_after_locked
    optional    boolean    body    Automatic monitor shutdown after screen locking. Options:
    **false**: disable;
    **true**: enable
  --policies.client.autoclose_monitor_options.autoclose_monitor_wait_time
    optional    integer    body    Time before automatic monitor shutdown, in second. The value ranges from 10 to 600,000. Default: **300**
  --policies.client.automatic_reconnection_interval
    optional    integer    body    Automatic reconnection interval, in second. The value ranges from 1 to 50. Default: **5**
  --policies.client.client_machine_join_domain
    optional    boolean    body    Whether to verify the domain of a terminal.
    **false**: disable;
    **true**: enable
  --policies.client.client_type.client_type_limit
    optional    boolean    body    Whether to enable terminal type login control.
    **false**: disable;
    **true**: enable
  --policies.client.client_type.options.sc_type_android
    optional    boolean    body    Whether to select the Android client. Options:
    **false**: not selected
    **true**: selected
  --policies.client.client_type.options.sc_type_h5
    optional    boolean    body    Whether to select the web client. Options:
    **false**: not selected
    **true**: selected
  --policies.client.client_type.options.sc_type_harmony_os
    optional    boolean    body    Whether to select the HarmonyOS client. Options:
    **false**: not selected
    **true**: selected
  --policies.client.client_type.options.sc_type_ios
    optional    boolean    body    Whether to select the iOS client. Options:
    **false**: not selected
    **true**: selected
  --policies.client.client_type.options.sc_type_linux
    optional    boolean    body    Whether to select the Linux client. Options:
    **false**: not selected
    **true**: selected
  --policies.client.client_type.options.sc_type_mac
    optional    boolean    body    Whether to select the macOS client. Options:
    **false**: not selected
    **true**: selected
  --policies.client.client_type.options.sc_type_window
    optional    boolean    body    Whether to select the Windows client. Options:
    **false**: not selected
    **true**: selected
  --policies.client.client_type.options.tc_type_all
    optional    boolean    body    Whether to select all hardware terminals. Options:
    **false**: not selected
    **true**: selected
  --policies.client.forbid_screen_capture
    optional    boolean    body    Whether to enable screen capture prevention. Options:
    **false**: disable;
    **true**: enable
  --policies.client.session_persistence_time
    optional    integer    body    Session persistence duration, in second. The value ranges from 0 to 180. Default: **180**
  --policies.cloud_storage.cloud_storage_enable
    optional    boolean    body    Whether to enable cloud storage. The options are:
    **false**: disabled
    **true**: enabled
  --policies.cloud_storage.options.cloud_storage_rule
    optional    string    body    Disk mounting path. The value is in JSON format and cannot exceed 500000 characters.
  --policies.custom.custom_configuration1_enable
    optional    boolean    body    Whether to enable custom configuration.
  --policies.custom.options.custom_configuration1_rule
    optional    string    body    Custom configuration rule.
  --policies.display.adaptive_bitrate_control_enable
    optional    boolean    body    Whether to enable adaptive bitrate. Options:
    **false**: disable;
    **true**: enable
  --policies.display.adaptive_bitrate_control_options.adaptive_average_quality_decrease_limit
    optional    integer    body    Decrease limit of adaptive average video quality. The value ranges from 1 to 50. Default: **1**
  --policies.display.adaptive_bitrate_control_options.adaptive_average_quality_increase_limit
    optional    integer    body    Increase limit of adaptive average video quality. The value ranges from 1 to 50. Default: **3**
  --policies.display.adaptive_bitrate_control_options.adaptive_average_quality_lower_limit
    optional    integer    body    Lower limit of adaptive average video quality. The value ranges from 5 to 50. Default: **15**
  --policies.display.adaptive_bitrate_control_options.adaptive_average_quality_upper_limit
    optional    integer    body    Upper limit of adaptive average video quality. The value ranges from 5 to 50. Default: **25**
  --policies.display.adaptive_bitrate_control_options.adaptive_bandwidth_lower_limit
    optional    integer    body    Adaptive bandwidth lower limit, in kbit/s. The value ranges from 100 to 20,000. Default: **500**
  --policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_decrease_limit
    optional    integer    body    Decrease limit of adaptive lossy compression quality. The value ranges from 1 to 100. Default: **10**
  --policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_increase_limit
    optional    integer    body    Increase limit of adaptive lossy compression quality. The value ranges from 1 to 100. Default: **5**
  --policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_lower_limit
    optional    integer    body    Lower limit of adaptive lossy compression quality. The value ranges from 1 to 100. Default: **60**
  --policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_upper_limit
    optional    integer    body    Upper limit of adaptive lossy compression quality. The value ranges from 1 to 100. Default: **85**
  --policies.display.adaptive_bitrate_control_options.adaptive_min_quality_decrease_limit
    optional    integer    body    Decrease limit of adaptive minimum video quality. The value ranges from 1 to 50. Default: **1**
  --policies.display.adaptive_bitrate_control_options.adaptive_min_quality_increase_limit
    optional    integer    body    Increase limit of adaptive minimum video quality. The value ranges from 1 to 50. Default: **3**
  --policies.display.adaptive_bitrate_control_options.adaptive_min_quality_lower_limit
    optional    integer    body    Lower limit of adaptive minimum video quality. The value ranges from 5 to 69. Default: **25**
  --policies.display.adaptive_bitrate_control_options.adaptive_min_quality_upper_limit
    optional    integer    body    Upper limit of adaptive minimum video quality. The value ranges from 5 to 69. Default: **30**
  --policies.display.adaptive_bitrate_control_options.expected_average_network_latency
    optional    integer    body    Expected average network latency, in millisecond. The value ranges from 1 to 2,000. Default: **160**
  --policies.display.adaptive_bitrate_control_options.max_add_framerate
    optional    integer    body    Frame rate control parameter 3. The value ranges from 0 to 120. Default: **20**
  --policies.display.adaptive_bitrate_control_options.min_add_framerate
    optional    integer    body    Frame rate control parameter 2. The value ranges from 0 to 120. Default: **8**
  --policies.display.adaptive_bitrate_control_options.min_dynamic_frame_rate
    optional    integer    body    Minimum dynamic frame rate (FPS). The value ranges from 1 to 60. Default: **17**
  --policies.display.adaptive_bitrate_control_options.min_dynamic_frame_rate_lv1
    optional    integer    body    Minimum dynamic frame rate level 1 (FPS). The value ranges from 1 to 60. Default: **17**
  --policies.display.adaptive_bitrate_control_options.min_dynamic_frame_rate_lv2
    optional    integer    body    Minimum dynamic frame rate level 2 (FPS). The value ranges from 1 to 60. Default: **10**
  --policies.display.adaptive_bitrate_control_options.network_latency_threshold1
    optional    integer    body    Network latency threshold 1 (ms). The value ranges from 1 to 2,000. Default: **160**
  --policies.display.adaptive_bitrate_control_options.network_latency_threshold2
    optional    integer    body    Network latency threshold 2 (ms). The value ranges from 1 to 2,000. Default: **300**
  --policies.display.adaptive_bitrate_control_options.peak_bandwidth_suppression_enable
    optional    boolean    body    Whether to enable peak bandwidth suppression. Options:
    **false**: disable;
    **true**: enable
  --policies.display.adaptive_bitrate_control_options.rtt_threshold
    optional    integer    body    Frame rate control parameter 1. The value ranges from 0 to 1,000. Default: **20**
  --policies.display.adaptive_bitrate_control_options.sub_framerate
    optional    integer    body    Frame rate control parameter 4. The value ranges from 0 to 120. Default: **25**
  --policies.display.application_recognition
    optional    string    body    Application recognition. A maximum of 1,024 characters are allowed.
  --policies.display.change_resolution_vm
    optional    boolean    body    Whether to enable resolution change. Options:
    **false**: disable;
    **true**: enable
  --policies.display.configuration1_enable
    optional    boolean    body    Whether to enable configuration item 1. Options:
    **false**: disable;
    **true**: enable
  --policies.display.default_mapping_order
    optional    string    body    Default screen mapping sequence. Default: **1, 2, 3, 4**
  --policies.display.display_level
    optional    string    body    Display level. Options:
    **LEVEL 1**
    **LEVEL 2**
    **LEVEL 3**
    **LEVEL 4** (default/recommended)
    **LEVEL 5**
  --policies.display.driver_delegation_latency
    optional    integer    body    Driver delegation latency (x 30 ms). The value ranges from 1 to 100. Default: **80**
  --policies.display.driver_delegation_mode_enable
    optional    boolean    body    Whether to enable driver delegation. Options:
    **false**: disable;
    **true**: enable
  --policies.display.duplicate_display_enable
    optional    boolean    body    Duplicate display. Options:
    **false**: disable;
    **true**: enable
  --policies.display.duplicate_display_mode
    optional    string    body    Duplicate display mode. Options:
    **One-to-One**: Only one channel is supported.
    **One-to-Many**: Multiple channels are supported.
  --policies.display.options.color_enhancement_enable
    optional    boolean    body    Whether to enable color enhancement for office work. Options:
    **false**: disable;
    **true**: enable
  --policies.display.options.deep_compression_options.deep_compression_level
    optional    string    body    Deep compression level. Options:
    **Compression grade 0**
    **Compression grade 1**
    **Compression grade 2**
    **Compression grade 3**
    **Compression grade 4**
    **Compression grade 5**
    **Compression grade 6**
    **Compression grade 7**
    **Compression grade 8**
    **Compression grade 9**
  --policies.display.options.display_bandwidth
    optional    integer    body    Bandwidth (kbit/s). The value ranges from 256 to 25,000. Default: **20,000**
  --policies.display.options.encoding_preset
    optional    string    body    Encoding preset. Options:
    **Preset 1**
    **Preset 2**
    **Preset 3**
    **Preset 4**
    **Preset 5**
    **Preset 6**
    **Preset 7**
  --policies.display.options.frame_rate
    optional    integer    body    Frame rate (FPS). The value ranges from 1 to 60. Default: **25**
  --policies.display.options.gop_size
    optional    integer    body    GOP size. The value ranges from 0 to 65535. Default: **100**
  --policies.display.options.lossless_compression_mode
    optional    string    body    Lossless compression. Options:
    **Basic Compression**
    **Deep Compression**
  --policies.display.options.lossy_compression_quality
    optional    integer    body    Lossy compression quality. The value ranges from 20 to 100. Default: **85**
  --policies.display.options.min_image_cache
    optional    integer    body    Minimum capacity for image cache (MB). The value ranges from 0 to 300. Default: **200**
  --policies.display.options.peak_video_bit_rate
    optional    integer    body    Peak video bitrate (kbit/s). The value ranges from 256 to 100,000. Default: **18,000**
  --policies.display.options.quality_bandwidth_first
    optional    string    body    Quality/Bandwidth first. Options:
    **Quality First**
    **Bandwidth First**
  --policies.display.options.smoothing_factor
    optional    integer    body    Lossy compression recognition threshold. The value ranges from 0 to 255. Default: **60**
  --policies.display.options.video_bit_rate_options.average_video_bit_rate
    optional    integer    body    Average video bitrate (kbit/s). The value ranges from 256 to 100,000. Default: **18,000**
  --policies.display.options.video_frame_rate
    optional    integer    body    Video frame rate (FPS). The value ranges from 1 to 60. Default: **30**
  --policies.display.options.video_quality_options.average_video_quality
    optional    integer    body    Average video quality. The value ranges from 5 to 59. Default: **15**
  --policies.display.options.video_quality_options.highest_video_quality
    optional    integer    body    Highest video quality. The value ranges from 1 to 59. Default: **7**
  --policies.display.options.video_quality_options.lowest_video_quality
    optional    integer    body    Lowest video quality. The value ranges from 5 to 69. Default: **25**
  --policies.display.rendering_acceleration_enable
    optional    boolean    body    Whether to enable rendering acceleration. Options:
    **false**: disable;
    **true**: enable
  --policies.display.rendering_acceleration_options.cyclical_natural_images_number
    optional    integer    body    Threshold of cyclical natural image quantity percentage. The value ranges from 0 to 100. Default: **2**
  --policies.display.rendering_acceleration_options.exiting_video_area_threshold
    optional    integer    body    Threshold of exiting the video area. The value ranges from 0 to 100. Default: **8**
  --policies.display.rendering_acceleration_options.frame_rate_statistical_length
    optional    integer    body    Frame rate statistical length. The value ranges from 2 to 100. Default: **4**
  --policies.display.rendering_acceleration_options.gpu_color_optimization_enable
    optional    boolean    body    Whether to enable GPU color optimization. Options:
    **false**: disable;
    **true**: enable
  --policies.display.rendering_acceleration_options.image_quality_threshold
    optional    integer    body    Image quality threshold. The value ranges from 0 to 100. Default: **0**
  --policies.display.rendering_acceleration_options.min_video_length
    optional    integer    body    Minimum video height. The value ranges from 0 to 1,280. Default: **191**
  --policies.display.rendering_acceleration_options.min_video_width
    optional    integer    body    Minimum video width. The value ranges from 0 to 1,280. Default: **191**
  --policies.display.rendering_acceleration_options.non_natural_image_percentage
    optional    string    body    Threshold of the non-natural image area percentage. The value ranges from 0.000001 to 1. Default: **0.85**
  --policies.display.rendering_acceleration_options.non_natural_images_number
    optional    integer    body    Threshold of non-natural image quantity percentage. The value ranges from 0 to 100. Default: **25**
  --policies.display.rendering_acceleration_options.refresh_frequency_threshold
    optional    integer    body    Refresh frequency threshold. The value ranges from 1 to 100. Default: **3**
  --policies.display.rendering_acceleration_options.single_frame_natural_percentage
    optional    string    body    Threshold of the single-frame natural image block percentage. The value ranges from 0.000001 to 1. Default: **0.3**
  --policies.display.rendering_acceleration_options.video_acceleration_enhancement_enable
    optional    boolean    body    Whether to enable video acceleration enhancement. Options:
    **false**: disable;
    **true**: enable
  --policies.display.rendering_acceleration_options.video_optimization_enable
    optional    boolean    body    Whether to enable video scene optimization. Options:
    **false**: disable;
    **true**: enable
  --policies.display.rendering_acceleration_options.video_recognition_threshold
    optional    integer    body    Video recognition threshold. The value ranges from 0 to 500. Default: **10**
  --policies.display.video_card_memory_size
    optional    integer    body    GPU card cache (MB). The value ranges from 0 to 64. Default: **64**
  --policies.display.video_latency
    optional    integer    body    Driver delegation video latency (x 30 ms). The value ranges from 1 to 100. Default: **80**
  --policies.domain_control.default_enabled
    optional    boolean    body    Default switch.
  --policies.domain_control.domain_rules
    optional    string    body    Domain name.
  --policies.file_and_clipboard.clip_length_limit_c2s
    optional    integer    body    Client clipboard length.
  --policies.file_and_clipboard.clip_length_limit_flag_c2s
    optional    boolean    body    Clipboard length.
  --policies.file_and_clipboard.clip_length_limit_flag_s2c
    optional    boolean    body    Clipboard length.
  --policies.file_and_clipboard.clip_length_limit_s2c
    optional    integer    body    Client clipboard length.
  --policies.file_and_clipboard.clipboard_redirection
    optional    string    body    Clipboard redirection. Options:
    **DISABLED** (default)
    **SERVER_TO_CLIENT_ENABLED** (from the server to the client)
    **CLIENT_TO_SERVER_ENABLED** (from the client to the server)
    **TWO_WAY_ENABLED** (two-way)
  --policies.file_and_clipboard.clipboard_redirection_options.clipboard_file_redirection_enable
    optional    boolean    body    Whether to enable clipboard file redirection. Options:
    **false**: disable;
    **true**: enable
  --policies.file_and_clipboard.clipboard_redirection_options.rich_text_redirection_enable
    optional    boolean    body    Whether to enable clipboard rich text redirection. Options:
    **false**: disable;
    **true**: enable
  --policies.file_and_clipboard.fd_mobile_client_redir_enable
    optional    boolean    body    Whether to enable mobile client file redirection. Options:
    **false**: disable;
    **true**: enable
  --policies.file_and_clipboard.file_redirection.options.cd_rom_drive_enable
    optional    boolean    body    Whether to enable CD-ROM drivers. Options:
    **false**: disable;
    **true**: enable
  --policies.file_and_clipboard.file_redirection.options.compression_switch_enable
    optional    boolean    body    Whether to enable compression. Options:
    **false**: disable;
    **true**: enable
  --policies.file_and_clipboard.file_redirection.options.compression_switch_options.compression_threshold
    optional    integer    body    Compression threshold (byte). The value ranges from 0 to 10,240. Default: **512**
  --policies.file_and_clipboard.file_redirection.options.compression_switch_options.minimum_compression_rate
    optional    integer    body    Minimum compression rate. The value ranges from 0 to 1,000. Default: **900**
  --policies.file_and_clipboard.file_redirection.options.fixed_drive_enable
    optional    boolean    body    Whether to enable fixed drivers (such as local disks). Options:
    **false**: disable;
    **true**: enable
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.good_network_latency
    optional    integer    body    Good network latency threshold (ms). The value ranges from 1 to 1,000. Default: **30**
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.normal_network_latency
    optional    integer    body    Normal network latency threshold (ms). The value ranges from 1 to 1,000. Default: **70**
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.poor_network_latency
    optional    integer    body    Poor network latency threshold (ms). The value ranges from 1 to 1,000. Default: **100**
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.quick_increasing_step
    optional    integer    body    Quick increasing step (KB). The value ranges from 1 to 100. Default: **20**
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.reducing_step
    optional    integer    body    Reducing step (KB). The value ranges from 1 to 100. Default: **20**
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.slow_increasing_step
    optional    integer    body    Slow increasing step (KB). The value ranges from 1 to 100. Default: **10**
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.start_speed
    optional    integer    body    Initial transmission speed (KB/s). The value ranges from 1 to 10,240. Default: **1,024**
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_block_size
    optional    integer    body    Speed test block size (KB). The value ranges from 64 to 1,024. Default: **64**
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_time_gap
    optional    integer    body    Speed test block interval (ms). The value ranges from 1,000 to 100,000. Default: **10,000**
  --policies.file_and_clipboard.file_redirection.options.fluid_control_switch_enable
    optional    boolean    body    Whether to enable rate limit. Options:
    **false**: disable;
    **true**: enable
  --policies.file_and_clipboard.file_redirection.options.linux_cdrom_drive_file_system_format
    optional    string    body    Linux CD-ROM driver file system format. Default: **cd9660|iso9660|udf**
  --policies.file_and_clipboard.file_redirection.options.linux_file_mount_path
    optional    string    body    Mount path of the Linux file system. Default: **\media|\Volumes|\swdb\mnt|\home|\storage|\tmp|\run\media**
  --policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_enable
    optional    boolean    body    Whether to enable the function of setting the file size in Linux. Options:
    **false**: disable;
    **true**: enable
  --policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_options.linux_file_size_supported_threshold
    optional    integer    body    File size threshold in Linux (byte). The value ranges from 0 to 4,096. Default: **100**
  --policies.file_and_clipboard.file_redirection.options.linux_fixed_drive_file_system_format
    optional    string    body    Linux fixed driver file system format.
  --policies.file_and_clipboard.file_redirection.options.linux_network_drive_file_system_format
    optional    string    body    Linux network driver file system format. Default: **smbfs|afpfs|cifs**
  --policies.file_and_clipboard.file_redirection.options.linux_removable_drive_file_system_format
    optional    string    body    Linux removable driver file system format. Default: **vfat|ntfs|msdos|fuseblk|sdcardfs|exfat|fuse.fdredir|lifs**
  --policies.file_and_clipboard.file_redirection.options.linux_root_dir_list
    optional    string    body    Mount path of the Linux root directory. Default: **\var\log**
  --policies.file_and_clipboard.file_redirection.options.linux_root_mount_switch_enable
    optional    boolean    body    Whether to enable root directory mount in Linux. Options:
    **false**: disable;
    **true**: enable
  --policies.file_and_clipboard.file_redirection.options.network_drive_enable
    optional    boolean    body    Whether to enable network drivers. Options:
    **false**: disable;
    **true**: enable
  --policies.file_and_clipboard.file_redirection.options.path_separator
    optional    string    body    Path separator. Default: **|**
  --policies.file_and_clipboard.file_redirection.options.removable_drive_enable
    optional    boolean    body    Whether to enable removable drivers (such as USB flash drives). Options:
    **false**: disable;
    **true**: enable
  --policies.file_and_clipboard.file_redirection.redirection_mode
    optional    string    body    File redirection. Options:
    **DISABLED** (default)
    **READ_ONLY**
    **READ_AND_WRITE**
  --policies.file_and_clipboard.file_redirection.redirection_send_file_options.read_write_speed
    optional    integer    body    Read/Write speed (kbit/s). The value ranges from 0 to 2147483647. Default: **0**
  --policies.file_and_clipboard.file_redirection.vm_send_file_client
    optional    boolean    body    Whether to enable the function of sending files from the VM to the client. Options:
    **false**: disable;
    **true**: enable
  --policies.keyboard_mouse.client_mouse_send_interval
    optional    integer    body    Interval for sending mouse device operations on the client. The value ranges from 1 to 30. Default: **30**
  --policies.keyboard_mouse.external_cursor_feedback
    optional    boolean    body    Whether to enable VM external cursor feedback. Options:
    **false**: disable;
    **true**: enable
  --policies.keyboard_mouse.joy_stick_flag
    optional    boolean    body    Joystick. Options:
    **false**: disable;
    **true**: enable
  --policies.keyboard_mouse.linux_client_keyboard_mode
    optional    string    body    Linux client keyboard mode. Options:
    **EVENT**: event mode for Linux client keyboards (default)
    **GRAPH**: graphics mode for Linux client keyboards
  --policies.keyboard_mouse.linux_client_mouse_mode
    optional    string    body    Linux client mouse device mode. Options:
    **EVENT**: event mode for Linux client mouse devices (default)
    **GRAPH**: graphics mode for Linux client mouse devices
  --policies.keyboard_mouse.mouse_feedback
    optional    string    body    VM mouse device feedback. Options:
    **SELFADAPTION**: adaptive mouse device feedback
    **FORCE**: forcible mouse device feedback
    **CLOSE**: no mouse device feedback
  --policies.keyboard_mouse.mouse_simulation_mode
    optional    string    body    VM mouse device simulation mode. Options:
    **ABSOLUTE_POSITION**: absolute position simulation
    **RELATIVE_POSITION**: relative position simulation
  --policies.keyboard_mouse.selfhelp_console_enable
    optional    boolean    body    Whether to enable preemption login to the self-help console. Options:
    **false**: disable;
    **true**: enable
  --policies.keyboard_mouse.special_keyboard
    optional    boolean    body    Special keyboard. Options:
    **false**: disable;
    **true**: enable
  --policies.keyboard_mouse.windows_client_keyboard_mode
    optional    string    body    Windows client keyboard mode. Options:
    **GLOBAL**: global mode for Windows client keyboards (default)
    **WINDOW**: windowed mode for for Windows client keyboards
  --policies.keyboard_mouse.windows_client_mouse_mode
    optional    string    body    Windows client mouse device mode. Options:
    **GLOBAL**: global mode for Windows client mouse devices
    **WINDOW**: windowed mode for Windows client mouse devices (default)
  --policies.peripherals.device_redirection.camera_redirection.options.camera_compression_method
    optional    string    body    Camera data compression method. The value is **H.264**.
  --policies.peripherals.device_redirection.camera_redirection.options.camera_frame_rate
    optional    integer    body    Camera frame rate (FPS). The value ranges from 1 to 30. Default: **15**
  --policies.peripherals.device_redirection.camera_redirection.options.camera_max_heigth
    optional    integer    body    Camera maximum height (pixel). The value ranges from 1 to 9999. Default: **3000**
  --policies.peripherals.device_redirection.camera_redirection.options.camera_max_width
    optional    integer    body    Camera maximum width (pixel). The value ranges from 1 to 9999. Default: **3000**
  --policies.peripherals.device_redirection.camera_redirection.video_compress_enable
    optional    boolean    body    Whether to enable camera redirection. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.device_redirection.hid_redirection.hid_redirection_enable
    optional    boolean    body    Whether to enable HID redirection. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.device_redirection.hid_redirection.options.hid_redirection_customization_policy
    optional    string    body    Custom HID redirection policy.
  --policies.peripherals.device_redirection.image_compression_level
    optional    string    body    Image compression level. Options:
    **none**
    **low** (highest speed)
    **medium** (medium speed)
    **high** (lowest speed)
    **lossless**
    **low-loss**
    **medium-loss**
    **high-loss**
  --policies.peripherals.device_redirection.printer_redirection.options.mobile_printer_enable
    optional    boolean    body    Mobile client printer redirection. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.device_redirection.printer_redirection.options.network_redirect_printer_enable
    optional    boolean    body    Whether to enable the network printer connection on the device. The options are:
    **false**: disabled
    **true**: enabled
  --policies.peripherals.device_redirection.printer_redirection.options.print_data_compression_mode
    optional    boolean    body    Whether to enable data compression. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.device_redirection.printer_redirection.options.sync_client_default_printer_enable
    optional    boolean    body    Whether to enable default client printer synchronization. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.device_redirection.printer_redirection.options.universal_printer_driver
    optional    string    body    Universal printer driver. By default, choose **Universal Printing PS** for Linux clients and **HDP XPSDrv Driver** for Windows clients. Options: **HDP XPSDrv Driver**; **Universal Printing PCL 5** **Universal Printing PCL 6** **Universal Printing PS**
  --policies.peripherals.device_redirection.printer_redirection.printer_enable
    optional    boolean    body    Whether to enable printer redirection. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.device_redirection.session_printer.options.session_printer_customization_policy
    optional    string    body    Custom session printer policy. A maximum of 1,000 characters are allowed.
  --policies.peripherals.device_redirection.session_printer.session_printer_enable
    optional    boolean    body    Whether to enable session printers. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.device_redirection.twain_redirection_enable
    optional    boolean    body    Whether to enable TWAIN device redirection. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.driver_interface_redirection.api_redir_driver_list
    optional    string    body    Custom drivers. Enter one or more driver file names or full paths of driver files installed on terminals. Separate file names or paths with semicolons (;). A maximum of 1,000 characters are allowed.
  --policies.peripherals.parallel_port_redirection.parallel_port_enable
    optional    boolean    body    Whether to enable parallel port redirection. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.serial_port_redirection.options.auto_connect_enable
    optional    boolean    body    Whether to enable automatic connection to client serial ports. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.serial_port_redirection.serial_port_enable
    optional    boolean    body    Whether to enable serial port redirection. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.usb_custom_policy_debug
    optional    string    body    Device debugging policy.
  --policies.peripherals.usb_device_common.common_options.remove_smart_card_disconnect_enable
    optional    boolean    body    Whether to enable smartcard removal to log out of user sessions. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.usb_device_common.pcsc_smart_card_enable
    optional    string    body    Whether to enable PC/SC smartcard redirection. Options:
    **Enable**: enabled
    **Closed**: closed
    **Disable**: disabled
  --policies.peripherals.usb_port_redirection.options.network_devices_enable
    optional    boolean    body    Whether to enable network devices, such as wireless NICs. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.usb_port_redirection.options.other_usb_devices_enable
    optional    boolean    body    Whether to enable the redirection of other USB devices. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.usb_port_redirection.options.usb_image_enable
    optional    boolean    body    Whether to enable image devices, such as scanners. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.usb_port_redirection.options.usb_printer_enable
    optional    boolean    body    Whether to enable print devices, such as printers. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.usb_port_redirection.options.usb_redirection_customization_policy
    optional    string    body    Custom policy for USB port redirection. The value contains a maximum of 18,000 characters.
  --policies.peripherals.usb_port_redirection.options.usb_redirection_mode
    optional    string    body    USB redirection mode. Options:
    **Classical mode**
    **Common mode**
  --policies.peripherals.usb_port_redirection.options.usb_smart_card_enable
    optional    boolean    body    Whether to enable smartcard devices, such as USB keys. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.usb_port_redirection.options.usb_storage_enable
    optional    boolean    body    Whether to enable storage devices, such as USB flash drives. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.usb_port_redirection.options.usb_video_enable
    optional    boolean    body    Whether to enable video devices, such as cameras. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.usb_port_redirection.options.wireless_devices_enable
    optional    boolean    body    Whether to enable wireless devices, such as Bluetooth. Options:
    **false**: disable;
    **true**: enable
  --policies.peripherals.usb_port_redirection.usb_enable
    optional    boolean    body    Whether to enable USB port redirection. Options:
    **false**: disable;
    **true**: enable
  --policies.personalized_data_mgmt.logoff_delete_user_configuration
    optional    boolean    body    Enables user folder redirection.
  --policies.personalized_data_mgmt.network_drive_mapping_enable
    optional    boolean    body    Enables user folder redirection.
  --policies.personalized_data_mgmt.network_drive_mapping_options.drive_letter
    optional    string    body    Path of an excluded folder.
  --policies.personalized_data_mgmt.network_drive_mapping_options.network_drive_mapping_path
    optional    string    body    Network drive mapping path.
  --policies.personalized_data_mgmt.personalized_data_mgmt_path
    optional    string    body    Personalized data management path.
  --policies.personalized_data_mgmt.user_data_roaming_enable
    optional    boolean    body    User data roaming.
  --policies.personalized_data_mgmt.user_data_roaming_options.exclude_folders_path
    optional    string    body    Path of an excluded folder.
  --policies.personalized_data_mgmt.user_data_roaming_options.profile_streaming_enable
    optional    boolean    body    Whether to enable profile streaming.
  --policies.personalized_data_mgmt.user_data_roaming_options.roamed_files_local_path
    optional    string    body    Local path of roamed files.
  --policies.personalized_data_mgmt.user_data_roaming_options.roaming_registry_method
    optional    string    body    Path of an excluded folder.
  --policies.personalized_data_mgmt.user_data_roaming_options.roaming_registry_path
    optional    string    body    Path of roaming registration.
  --policies.personalized_data_mgmt.user_folder_redirection_enable
    optional    boolean    body    Enables user folder redirection.
  --policies.personalized_data_mgmt.user_folder_redirection_options.appData_roaming_enale
    optional    boolean    body    Enables application data roaming.
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_contacts
    optional    boolean    body    Audio recording.
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_desktop
    optional    boolean    body    Desktop redirection.
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_documents
    optional    boolean    body    Document.
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_downloads
    optional    boolean    body    Download.
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_favorites
    optional    boolean    body    Favorite.
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_links
    optional    boolean    body    Link
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_music
    optional    boolean    body    Music.
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_pictures
    optional    boolean    body    Photo.
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_saved_games
    optional    boolean    body    Game storage.
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_searches
    optional    boolean    body    Search.
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_start_menu
    optional    boolean    body    Start menu.
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_videos
    optional    boolean    body    Audio recording.
  --policies.personalized_data_mgmt.user_folder_redirection_options.restore_local_directories_enable
    optional    boolean    body    Enables the restoration of local directories.
  --policies.record_audit.enable
    optional    boolean    body    Whether to enable screen recording audit. Options:
    **false**: disable;
    **true**: enable
  --policies.record_audit.obs_bucket_name
    optional    string    body    OBS bucket name.
  --policies.record_audit.obs_bucket_source
    optional    string    body    OBS bucket source. Options:
    **AUTO_CREATE**: automatically created
    **CREATED**: created
  --policies.record_audit.reminder_frequency
    optional    integer    body    Screen recording audit notification frequency (days/notification) during login. The value ranges from 1 to 30 days. The value **0** indicates that a notification is sent for each login.
  --policies.record_audit.retention_duration
    optional    integer    body    Retention period of a screen recording file, in days. The value ranges from 1 to 180. **0** indicates that the file is retained permanently.
  --policies.record_audit.rules.rule.app_black_list
    optional    string    body    Whether to enable or disable the application blacklist. Blacklisted applications will be ignored.
  --policies.record_audit.rules.rule.app_filter_type
    optional    string    body    Application filtering type, either **black** (blacklist) or **white** (whitelist).
  --policies.record_audit.rules.rule.app_white_list
    optional    string    body    Whether to enable or disable the application whitelist. If it is enabled, only the whitelisted applications are monitored.
  --policies.record_audit.rules.rule.audio_record
    optional    boolean    body    Whether to enable audio recording. Options:
    **false**: disable;
    **true**: enable
  --policies.record_audit.rules.rule.duration
    optional    string    body    Duration of a single video recording file, in minutes. The value can be **10**, **20**, **30**, or **60**.
  --policies.record_audit.rules.rule.event_enable
    optional    boolean    body    Whether to enable key event audit. Options:
    **false**: disabled
    **true**: enabled
  --policies.record_audit.rules.rule.file_suffix
    optional    string    body    File name extension. Use vertical bars (|) to separate multiple file name extensions.
  --policies.record_audit.rules.rule.fps
    optional    string    body    Recording frame rate. The value can be **2**, **5**, **10**, or **15**.
  --policies.record_audit.rules.rule.interval_record_end_time
    optional    string    body    End time of interval-based screen recording. This parameter is valid only when **interval** is used. The format is hh:mm.
  --policies.record_audit.rules.rule.interval_record_start_time
    optional    string    body    Start time of interval-based screen recording. This parameter is valid only when **interval** is used. The format is hh:mm.
  --policies.record_audit.rules.rule.op_type
    optional    string    body    Operation triggering type. This parameter is valid only when **userOperations** is used. Options:
    **input**: Screen recording is started once the user enters content.
    **filecopy**: Screen recording is started once the user copies a file.
  --policies.record_audit.rules.rule.record_type
    optional    string    body    Recording type. Options:
    **whole**: continuous screen recording
    **interval**: interval screen recording
    **userOperations**: screen recording by users
    **sessionMonitoring**: screen recording of the session lifecycle
  --policies.record_audit.rules.rule.regit_paths
    optional    string    body    Registry path. Use vertical bars (|) to separate multiple registry paths.
  --policies.record_audit.rules.rule.resolution
    optional    string    body    Resolution settings. The value can be **720P**, **1080P**, or **original**.
  --policies.record_audit.storage_type
    optional    string    body    Storage type. Options:
    **OBS**: OBS bucket
    **SFTP**: SFTP interconnection
  --policies.seamless.options.seamless_apply_path
    optional    string    body    Software path. A maximum of 1,000 characters are allowed.
  --policies.seamless.seamless_enable
    optional    boolean    body    Whether to enable audio/video bypass. Options:
    **false**: disable;
    **true**: enable
  --policies.session.auto_lock_end_time
    optional    string    body    Time when locking takes effect. The format is hh:mm:ss.
  --policies.session.auto_lock_start_time
    optional    string    body    Time when the lock starts to take effect. The format is hh:mm:ss.
  --policies.session.disconnect_on_lock_flag
    optional    boolean    body    Whether to disconnect after the screen is locked.
  --policies.session.is_lock_screen_on_disconnect
    optional    boolean    body    Whether the screen is locked upon disconnection.
  --policies.session.self_help_console
    optional    boolean    body    Whether to enable preemption login to the self-help console. Options: **false**: disable; **true**: enable
  --policies.session.vdi.auto_lock_enable
    optional    boolean    body    Whether to enable automatic screen locking. Options: **false**: disable; **true**: enable
  --policies.session.vdi.auto_lock_options.auto_disconnect
    optional    string    body    Automatic disconnection or logout. Options: **AUTO_DISCONNECT** (automatic disconnection); **AUTO_LOGOUT** (automatic logout); **DISABLED** (disabled); **AUTO_RESTART** (default, automatic restart); **AUTO_STOP** (automatic shutdown); **HIBERNATE** (hibernation)
  --policies.session.vdi.auto_lock_options.auto_lock_minutes
    optional    integer    body    Time before screen locking, in minute. The value ranges from 3 to 86,400. Default: **10**
  --policies.session.vdi.auto_lock_options.options.auto_disconnect_minutes
    optional    integer    body    Time before disconnection or logout, in minute. The value ranges from 1 to 86,400. Default: **1,440**
  --policies.session.vdi.disconnect_hibernate_enable
    optional    boolean    body    Whether to enable automatic logout upon disconnection. Options: **0**: disable; **1**: enable
  --policies.session.vdi.disconnect_hibernate_options.disconnect_hibernate_minutes
    optional    integer    body    Hibernation duration upon disconnection.
  --policies.session.vdi.disconnect_logout_enable
    optional    integer    body    Whether to enable automatic logout upon disconnection. Options: **0**: disable; **1**: enable
  --policies.session.vdi.disconnect_logout_options.disconnect_logout_minutes
    optional    integer    body    Time before automatic logout upon disconnection, in minute. The value ranges from 3 to 86,400. Default: **10**
  --policies.session.vdi.ignore_power_status
    optional    boolean    body    Force power management.
  --policies.session.vdi.no_operation_hibernate_enable
    optional    boolean    body    Whether to enable automatic logout upon disconnection. Options: **0**: disable; **1**: enable
  --policies.session.vdi.no_operation_hibernate_options.no_operation_hibernate_minutes
    optional    integer    body    Policy group ID.
  --policies.user_profile.options.redir_exclude_common_folders
    optional    string    body    Common folders excluded, in JSON format.
  --policies.user_profile.options.redir_exclude_copy0s
    optional    string    body    Custom folders prohibited (copy base = 0, copy back = 0), in JSON format.
  --policies.user_profile.options.redir_exclude_copy1s
    optional    string    body    Custom folders prohibited (copy base = 0, copy back = 1), in JSON format.
  --policies.user_profile.options.redir_exclude_copy2s
    optional    string    body    Custom folders prohibited (copy base = 1, copy back = 0), in JSON format.
  --policies.user_profile.options.redir_exclude_copy3s
    optional    string    body    Custom folders prohibited (copy base = 1, copy back = 1), in JSON format.
  --policies.user_profile.options.redir_exclude_includes
    optional    string    body    Custom folders allowed, in JSON format.
  --policies.user_profile.options.user_profile_rule
    optional    string    body    Content of a configuration item, in JSON format.
  --policies.user_profile.user_profile_enable
    optional    boolean    body    Whether to enable the UPM configuration. The options are:
    **false**: disabled
    **true**: enabled
  --policies.virtual_channel.options.custom_virtual_channel_name
    optional    string    body    Custom registered virtual channel name. Currently, only ASCII characters are supported. The value can contain a maximum of 65,535 characters.
  --policies.virtual_channel.options.third_party_plugin_name
    optional    string    body    Third-party plug-in name. The value can contain a maximum of 65,535 characters.
  --policies.virtual_channel.options.virtual_channel_plugin_details
    optional    string    body    Virtual channel download details (Base64-encrypted). Before encryption, only ASCII characters are supported. The value can contain a maximum of 65,535 characters.
  --policies.virtual_channel.virtual_channel_control_enable
    optional    boolean    body    Whether to enable the virtual channel policy. Options: **false**: disable; **true**: enable
  --policies.watermark.options.color
    optional    string    body    Color. Format: **RRGGBB**. Default: **2a2a2a**
  --policies.watermark.options.content_color
    optional    string    body    Content color.
  --policies.watermark.options.content_customized
    optional    string    body    Custom content, which cannot contain special characters such as >.
  --policies.watermark.options.content_item_count
    optional    integer    body    Number of watermarks. The value ranges from 1 to 30. Default: **1**
  --policies.watermark.options.display_format
    optional    string    body    Watermark content display format.
  --policies.watermark.options.font_size
    optional    integer    body    Font size. The value ranges from 1 to 200. Default: **30**
  --policies.watermark.options.lean
    optional    integer    body    Tilt. The value ranges from –90 to 90. Default: **–45**
  --policies.watermark.options.opacity_setting
    optional    string    body    Opacity (%). The value ranges from 0 to 100. Default: **12.5**
  --policies.watermark.options.show_style
    optional    string    body    Display mode. Options: **FIXED** (fixed position); **RANDOM** (random motion)
  --policies.watermark.options.user_extend_info
    optional    string    body    Extended user information.
  --policies.watermark.options.user_extend_info_switch
    optional    boolean    body    Whether to enable extended user information. **false**: disable; **true**: enable
  --policies.watermark.options.watermark_security_access
    optional    boolean    body    Whether to enable the security-first mode.
  --policies.watermark.watermark_enable
    optional    boolean    body    Indicates whether to enable the watermark policy. Options: **false**: disable; **true**: enable
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdatePoliciesOfPolicyGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdatePoliciesOfPolicyGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "policies": {
      "audio": {
        "audio_redirection_enable": true,
        "audio_transmission_mode": "string",
        "play_agc": "string",
        "play_amplitude_threshold": "string",
        "play_classification": "string",
        "play_crc": "string",
        "play_delay_threshold": "string",
        "play_denoising": "string",
        "play_device_mode": "string",
        "play_prefill_data": "string",
        "play_quality": "string",
        "play_redirection_enable": true,
        "play_volume": "string",
        "play_volume_ratio": "string",
        "record_agc": "string",
        "record_amplitude_threshold": "string",
        "record_classification": "string",
        "record_crc": "string",
        "record_delay_threshold": "string",
        "record_denoising": "string",
        "record_device_mode": "string",
        "record_quality": "string",
        "record_redirection_enable": true,
        "record_volume": "string",
        "record_volume_ratio": "string"
      },
      "client": {
        "autoclose_monitor_after_locked": true,
        "autoclose_monitor_options": {
          "autoclose_monitor_wait_time": 0
        },
        "automatic_reconnection_interval": 0,
        "client_machine_join_domain": true,
        "client_type": {
          "client_type_limit": true,
          "options": {
            "sc_type_android": true,
            "sc_type_h5": true,
            "sc_type_harmony_os": true,
            "sc_type_ios": true,
            "sc_type_linux": true,
            "sc_type_mac": true,
            "sc_type_window": true,
            "tc_type_all": true
          }
        },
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
          "custom_configuration1_rule": "string"
        }
      },
      "display": {
        "adaptive_bitrate_control_enable": true,
        "adaptive_bitrate_control_options": {
          "adaptive_average_quality_decrease_limit": 0,
          "adaptive_average_quality_increase_limit": 0,
          "adaptive_average_quality_lower_limit": 0,
          "adaptive_average_quality_upper_limit": 0,
          "adaptive_bandwidth_lower_limit": 0,
          "adaptive_compression_quality_decrease_limit": 0,
          "adaptive_compression_quality_increase_limit": 0,
          "adaptive_compression_quality_lower_limit": 0,
          "adaptive_compression_quality_upper_limit": 0,
          "adaptive_min_quality_decrease_limit": 0,
          "adaptive_min_quality_increase_limit": 0,
          "adaptive_min_quality_lower_limit": 0,
          "adaptive_min_quality_upper_limit": 0,
          "expected_average_network_latency": 0,
          "max_add_framerate": 0,
          "min_add_framerate": 0,
          "min_dynamic_frame_rate": 0,
          "min_dynamic_frame_rate_lv1": 0,
          "min_dynamic_frame_rate_lv2": 0,
          "network_latency_threshold1": 0,
          "network_latency_threshold2": 0,
          "peak_bandwidth_suppression_enable": true,
          "rtt_threshold": 0,
          "sub_framerate": 0
        },
        "application_recognition": "string",
        "change_resolution_vm": true,
        "configuration1_enable": true,
        "default_mapping_order": "string",
        "display_level": "LEVEL1",
        "driver_delegation_latency": 0,
        "driver_delegation_mode_enable": true,
        "duplicate_display_enable": true,
        "duplicate_display_mode": "string",
        "options": {
          "color_enhancement_enable": true,
          "deep_compression_options": {
            "deep_compression_level": "string"
          },
          "display_bandwidth": 0,
          "encoding_preset": "string",
          "frame_rate": 0,
          "gop_size": 0,
          "lossless_compression_mode": "string",
          "lossy_compression_quality": 0,
          "min_image_cache": 0,
          "peak_video_bit_rate": 0,
          "quality_bandwidth_first": "string",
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
          "cyclical_natural_images_number": 0,
          "exiting_video_area_threshold": 0,
          "frame_rate_statistical_length": 0,
          "gpu_color_optimization_enable": true,
          "image_quality_threshold": 0,
          "min_video_length": 0,
          "min_video_width": 0,
          "non_natural_image_percentage": "string",
          "non_natural_images_number": 0,
          "refresh_frequency_threshold": 0,
          "single_frame_natural_percentage": "string",
          "video_acceleration_enhancement_enable": true,
          "video_optimization_enable": true,
          "video_recognition_threshold": 0
        },
        "video_card_memory_size": 0,
        "video_latency": 0
      },
      "domain_control": {
        "default_enabled": true,
        "domain_rules": "string"
      },
      "file_and_clipboard": {
        "clip_length_limit_c2s": 0,
        "clip_length_limit_flag_c2s": true,
        "clip_length_limit_flag_s2c": true,
        "clip_length_limit_s2c": 0,
        "clipboard_redirection": "DISABLED",
        "clipboard_redirection_options": {
          "clipboard_file_redirection_enable": true,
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
      "keyboard_mouse": {
        "client_mouse_send_interval": 0,
        "external_cursor_feedback": true,
        "joy_stick_flag": true,
        "linux_client_keyboard_mode": "EVENT",
        "linux_client_mouse_mode": "EVENT",
        "mouse_feedback": "SELFADAPTION",
        "mouse_simulation_mode": "ABSOLUTE_POSITION",
        "selfhelp_console_enable": true,
        "special_keyboard": true,
        "windows_client_keyboard_mode": "GLOBAL",
        "windows_client_mouse_mode": "GLOBAL"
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
          "hid_redirection": {
            "hid_redirection_enable": true,
            "options": {
              "hid_redirection_customization_policy": "string"
            }
          },
          "image_compression_level": "string",
          "printer_redirection": {
            "options": {
              "mobile_printer_enable": true,
              "network_redirect_printer_enable": true,
              "print_data_compression_mode": true,
              "sync_client_default_printer_enable": true,
              "universal_printer_driver": "string"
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
        "driver_interface_redirection": {
          "api_redir_driver_list": "string"
        },
        "parallel_port_redirection": {
          "parallel_port_enable": true
        },
        "serial_port_redirection": {
          "options": {
            "auto_connect_enable": true
          },
          "serial_port_enable": true
        },
        "usb_custom_policy_debug": "string",
        "usb_device_common": {
          "common_options": {
            "remove_smart_card_disconnect_enable": true
          },
          "pcsc_smart_card_enable": "string"
        },
        "usb_port_redirection": {
          "options": {
            "network_devices_enable": true,
            "other_usb_devices_enable": true,
            "usb_image_enable": true,
            "usb_printer_enable": true,
            "usb_redirection_customization_policy": "string",
            "usb_redirection_mode": "string",
            "usb_smart_card_enable": true,
            "usb_storage_enable": true,
            "usb_video_enable": true,
            "wireless_devices_enable": true
          },
          "usb_enable": true
        }
      },
      "personalized_data_mgmt": {
        "logoff_delete_user_configuration": true,
        "network_drive_mapping_enable": true,
        "network_drive_mapping_options": {
          "drive_letter": "string",
          "network_drive_mapping_path": "string"
        },
        "personalized_data_mgmt_path": "string",
        "user_data_roaming_enable": true,
        "user_data_roaming_options": {
          "exclude_folders_path": "string",
          "profile_streaming_enable": true,
          "roamed_files_local_path": "string",
          "roaming_registry_method": "string",
          "roaming_registry_path": "string"
        },
        "user_folder_redirection_enable": true,
        "user_folder_redirection_options": {
          "appData_roaming_enale": true,
          "redirec_contacts": true,
          "redirec_desktop": true,
          "redirec_documents": true,
          "redirec_downloads": true,
          "redirec_favorites": true,
          "redirec_links": true,
          "redirec_music": true,
          "redirec_pictures": true,
          "redirec_saved_games": true,
          "redirec_searches": true,
          "redirec_start_menu": true,
          "redirec_videos": true,
          "restore_local_directories_enable": true
        }
      },
      "record_audit": {
        "enable": true,
        "obs_bucket_name": "string",
        "obs_bucket_source": "string",
        "reminder_frequency": 0,
        "retention_duration": 0,
        "rules": {
          "rule": {
            "app_black_list": "string",
            "app_filter_type": "string",
            "app_white_list": "string",
            "audio_record": true,
            "duration": "string",
            "event_enable": true,
            "file_suffix": "string",
            "fps": "string",
            "interval_record_end_time": "string",
            "interval_record_start_time": "string",
            "op_type": "string",
            "record_type": "string",
            "regit_paths": "string",
            "resolution": "string"
          }
        },
        "storage_type": "string"
      },
      "seamless": {
        "options": {
          "seamless_apply_path": "string"
        },
        "seamless_enable": true
      },
      "session": {
        "auto_lock_end_time": "string",
        "auto_lock_start_time": "string",
        "disconnect_on_lock_flag": true,
        "is_lock_screen_on_disconnect": true,
        "self_help_console": true,
        "vdi": {
          "auto_lock_enable": true,
          "auto_lock_options": {
            "auto_disconnect": "AUTO_DISCONNECT",
            "auto_lock_minutes": 0,
            "options": {
              "auto_disconnect_minutes": 0
            }
          },
          "disconnect_hibernate_enable": true,
          "disconnect_hibernate_options": {
            "disconnect_hibernate_minutes": 0
          },
          "disconnect_logout_enable": 0,
          "disconnect_logout_options": {
            "disconnect_logout_minutes": 0
          },
          "ignore_power_status": true,
          "no_operation_hibernate_enable": true,
          "no_operation_hibernate_options": {
            "no_operation_hibernate_minutes": 0
          }
        }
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
      "virtual_channel": {
        "options": {
          "custom_virtual_channel_name": "string",
          "third_party_plugin_name": "string",
          "virtual_channel_plugin_details": "string"
        },
        "virtual_channel_control_enable": true
      },
      "watermark": {
        "options": {
          "color": "string",
          "content_color": "522857002",
          "content_customized": "string",
          "content_item_count": 0,
          "display_format": "{\"AlignMode\":\"left\",\"DateTimeFormat\":\"DT\",\"DateFormat\":\"yyyy-mm-dd\",\"TimeFormat\":\"hh:mm:ss\",\"RepeatCount\":2,\"RepeatInterval\":10,\"DisplayFormat\":{\"Content1\":\"CustomContent\",\"Interval1\":\"n\",\"Content2\":\"UserName\",\"Interval2\":\"4\",\"Content3\":\"DateTime\"}}",
          "font_size": 0,
          "lean": 0,
          "opacity_setting": "string",
          "show_style": "FIXED",
          "user_extend_info": "string",
          "user_extend_info_switch": true,
          "watermark_security_access": false
        },
        "watermark_enable": true
      }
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
hcloud Workspace UpdatePoliciesOfPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policies.peripherals.usb_custom_policy_debug
    string    Device debugging policy.
  policies.peripherals.usb_port_redirection.usb_enable
    boolean    Whether to enable USB port redirection. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.usb_port_redirection.options.usb_image_enable
    boolean    Whether to enable image devices, such as scanners. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.usb_port_redirection.options.usb_video_enable
    boolean    Whether to enable video devices, such as cameras. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.usb_port_redirection.options.usb_printer_enable
    boolean    Whether to enable print devices, such as printers. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.usb_port_redirection.options.usb_storage_enable
    boolean    Whether to enable storage devices, such as USB flash drives. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.usb_port_redirection.options.wireless_devices_enable
    boolean    Whether to enable wireless devices, such as Bluetooth. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.usb_port_redirection.options.network_devices_enable
    boolean    Whether to enable network devices, such as wireless NICs. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.usb_port_redirection.options.usb_smart_card_enable
    boolean    Whether to enable smartcard devices, such as USB keys. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.usb_port_redirection.options.other_usb_devices_enable
    boolean    Whether to enable the redirection of other USB devices. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.usb_port_redirection.options.usb_redirection_customization_policy
    string    Custom policy for USB port redirection. The value contains a maximum of 18,000 characters.
  policies.peripherals.usb_port_redirection.options.usb_redirection_mode
    string    USB redirection mode. Options:
    **Classical mode**
    **Common mode**
  policies.peripherals.device_redirection.printer_redirection.printer_enable
    boolean    Whether to enable printer redirection. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.device_redirection.printer_redirection.options.mobile_printer_enable
    boolean    Mobile client printer redirection. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.device_redirection.printer_redirection.options.print_data_compression_mode
    boolean    Whether to enable data compression. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.device_redirection.printer_redirection.options.sync_client_default_printer_enable
    boolean    Whether to enable default client printer synchronization. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.device_redirection.printer_redirection.options.universal_printer_driver
    string    Universal printer driver. By default, choose **Universal Printing PS** for Linux clients and **HDP XPSDrv Driver** for Windows clients. Options: **HDP XPSDrv Driver**; **Universal Printing PCL 5** **Universal Printing PCL 6** **Universal Printing PS**
  policies.peripherals.device_redirection.printer_redirection.options.network_redirect_printer_enable
    boolean    Whether to enable the network printer connection on the device. The options are:
    **false**: disabled
    **true**: enabled
  policies.peripherals.device_redirection.session_printer.session_printer_enable
    boolean    Whether to enable session printers. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.device_redirection.session_printer.options.session_printer_customization_policy
    string    Custom session printer policy. A maximum of 1,000 characters are allowed.
  policies.peripherals.device_redirection.camera_redirection.video_compress_enable
    boolean    Whether to enable camera redirection. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.device_redirection.camera_redirection.options.camera_frame_rate
    integer    Camera frame rate (FPS). The value ranges from 1 to 30. Default: **15**
  policies.peripherals.device_redirection.camera_redirection.options.camera_max_width
    integer    Camera maximum width (pixel). The value ranges from 1 to 9999. Default: **3000**
  policies.peripherals.device_redirection.camera_redirection.options.camera_max_heigth
    integer    Camera maximum height (pixel). The value ranges from 1 to 9999. Default: **3000**
  policies.peripherals.device_redirection.camera_redirection.options.camera_compression_method
    string    Camera data compression method. The value is **H.264**.
  policies.peripherals.device_redirection.twain_redirection_enable
    boolean    Whether to enable TWAIN device redirection. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.device_redirection.image_compression_level
    string    Image compression level. Options:
    **none**
    **low** (highest speed)
    **medium** (medium speed)
    **high** (lowest speed)
    **lossless**
    **low-loss**
    **medium-loss**
    **high-loss**
  policies.peripherals.device_redirection.hid_redirection.hid_redirection_enable
    boolean    Whether to enable HID redirection. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.device_redirection.hid_redirection.options.hid_redirection_customization_policy
    string    Custom HID redirection policy.
  policies.peripherals.usb_device_common.pcsc_smart_card_enable
    string    Whether to enable PC/SC smartcard redirection. Options:
    **Enable**: enabled
    **Closed**: closed
    **Disable**: disabled
  policies.peripherals.usb_device_common.common_options.remove_smart_card_disconnect_enable
    boolean    Whether to enable smartcard removal to log out of user sessions. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.serial_port_redirection.serial_port_enable
    boolean    Whether to enable serial port redirection. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.serial_port_redirection.options.auto_connect_enable
    boolean    Whether to enable automatic connection to client serial ports. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.parallel_port_redirection.parallel_port_enable
    boolean    Whether to enable parallel port redirection. Options:
    **false**: disable;
    **true**: enable
  policies.peripherals.driver_interface_redirection.api_redir_driver_list
    string    Custom drivers. Enter one or more driver file names or full paths of driver files installed on terminals. Separate file names or paths with semicolons (;). A maximum of 1,000 characters are allowed.
  policies.audio.audio_redirection_enable
    boolean    Whether to enable audio redirection. Options:
    **false**: disable;
    **true**: enable
  policies.audio.play_volume
    string    Playback volume.
    If this parameter is not specified, the value is **Do Not Set Volume**.
    Volume setting. The value ranges from 10 to 100, and the interval between two adjacent values is 5 in ascending order, for example, 10, 15, 20, and 25.
  policies.audio.play_volume_ratio
    string    Playback volume ratio. Options:
    If this parameter is not specified, the value is **Do Not Set Volume Ratio**.
    **Low**
    **Middle**: medium
    **High**
  policies.audio.record_volume
    string    Recording volume.
    If this parameter is not specified, the value is **Do Not Set Volume**.
    Volume setting. The value ranges from 10 to 100, and the interval between two adjacent values is 5 in ascending order, for example, 10, 15, 20, and 25.
  policies.audio.record_volume_ratio
    string    Recording volume ratio. Options:
    If this parameter is not specified, the value is **Do Not Set Volume Ratio**.
    **Low**
    **Middle**: medium
    **High**
  policies.audio.audio_transmission_mode
    string    Audio transmission mode. Options:
    **Reliable Transmission**
    **Real Time Transmission**
  policies.audio.play_redirection_enable
    boolean    Whether to enable playback redirection. Options:
    **false**: disable;
    **true**: enable
  policies.audio.play_classification
    string    Playback scenario. Options:
    **Lossless**
    **Speech Call**
    **Music Play**
    **Automatic Identification**
  policies.audio.play_quality
    string    Playback quality. Options:
    **Low**
    **Middle**: medium
    **High**
  policies.audio.play_denoising
    string    Playback denoising. Options:
    Disabled.
    Enabled: The value ranges from –100 to –5, and the interval between two adjacent values is 5 in ascending order, for example, –100, –95, –90, and –85.
  policies.audio.play_agc
    string    Playback AGC. Options: Disabled. Enabled: The value ranges from 4,000 to 32,000. From 10,000 on, the interval between two adjacent values is 1,000 in ascending order, for example, 4,000, 6,000, 8,000, 10,000, 11,000, 12,000 and 13,000.
  policies.audio.play_crc
    string    Playback CRC. Options:
    **Disable CRC**
    **Enable CRC**
  policies.audio.play_device_mode
    string    Playback device mode. Options:
    **Play Device In Shared Mode**
    **Play Device In Exclusive Mode**
  policies.audio.play_delay_threshold
    string    Playback delay threshold. The value ranges from 160 to 2,500. The values less than 400 are in ascending order with an interval of 40, and the values between 400 and 1,000 are in ascending order with an interval of 50. For example, the values can be as follows: 2,500, 2,000, 1,800, 1,500, 1,200, 1,000, 950, 900, 850.
  policies.audio.play_amplitude_threshold
    string    Playback amplitude threshold. The values can be: 2,048, 4,096, 5,120, 6,144, 7,168, 8,192.
  policies.audio.play_prefill_data
    string    Playback prefill data. Options: **Do Not Prefill Data**; **Prefill Data**: The value ranges from 50 to 2,000. The values less than 250 are in an ascending order with an interval of 50, and the values between 250 and 500 are in an ascending order with an interval of 100. For example, the values can be as follows: 2,000, 1,500, 1,000, 500, 400, 300, 250.
  policies.audio.record_redirection_enable
    boolean    Whether to enable recording redirection. Options:
    **false**: disable;
    **true**: enable
  policies.audio.record_classification
    string    Recording scenario. Options:
    **Lossless**
    **Speech Call**
    **Music Record**
    **Automatic Identification**
  policies.audio.record_quality
    string    Recording quality. Options:
    **Low**
    **Middle**: medium
    **High**
  policies.audio.record_denoising
    string    Recording denoising. Options:
    Disabled.
    Enabled: The value ranges from –100 to –5, and the interval between two adjacent values is 5 in ascending order, for example, –100, –95, –90, and –85.
  policies.audio.record_agc
    string    Recording AGC. Options: Disabled. Enabled: The value ranges from 4,000 to 32,000. From 10,000 on, the interval between two adjacent values is 1,000 in ascending order, for example, 4,000, 6,000, 8,000, 10,000, 11,000, 12,000 and 13,000.
  policies.audio.record_crc
    string    Recording CRC. Options:
    **Disable CRC**
    **Enable CRC**
  policies.audio.record_device_mode
    string    Recording device mode. Options:
    **Record Device In Shared Mode**
    **Record Device In Exclusive Mode**
  policies.audio.record_delay_threshold
    string    Recording delay threshold. The value ranges from 160 to 2,500. The values less than 400 are in ascending order with an interval of 40, and the values between 400 and 1,000 are in ascending order with an interval of 50. For example, the values can be as follows: 2,500, 2,000, 1,800, 1,500, 1,200, 1,000, 950, 900, 850.
  policies.audio.record_amplitude_threshold
    string    Recording amplitude threshold. The values can be: 2,048, 4,096, 5,120, 6,144, 7,168, 8,192.
  policies.client.automatic_reconnection_interval
    integer    Automatic reconnection interval, in second. The value ranges from 1 to 50. Default: **5**
  policies.client.session_persistence_time
    integer    Session persistence duration, in second. The value ranges from 0 to 180. Default: **180**
  policies.client.autoclose_monitor_after_locked
    boolean    Automatic monitor shutdown after screen locking. Options:
    **false**: disable;
    **true**: enable
  policies.client.autoclose_monitor_options.autoclose_monitor_wait_time
    integer    Time before automatic monitor shutdown, in second. The value ranges from 10 to 600,000. Default: **300**
  policies.client.forbid_screen_capture
    boolean    Whether to enable screen capture prevention. Options:
    **false**: disable;
    **true**: enable
  policies.client.client_machine_join_domain
    boolean    Whether to verify the domain of a terminal.
    **false**: disable;
    **true**: enable
  policies.client.client_type.client_type_limit
    boolean    Whether to enable terminal type login control.
    **false**: disable;
    **true**: enable
  policies.client.client_type.options.sc_type_window
    boolean    Whether to select the Windows client. Options:
    **false**: not selected
    **true**: selected
  policies.client.client_type.options.sc_type_mac
    boolean    Whether to select the macOS client. Options:
    **false**: not selected
    **true**: selected
  policies.client.client_type.options.sc_type_android
    boolean    Whether to select the Android client. Options:
    **false**: not selected
    **true**: selected
  policies.client.client_type.options.sc_type_linux
    boolean    Whether to select the Linux client. Options:
    **false**: not selected
    **true**: selected
  policies.client.client_type.options.sc_type_h5
    boolean    Whether to select the web client. Options:
    **false**: not selected
    **true**: selected
  policies.client.client_type.options.sc_type_ios
    boolean    Whether to select the iOS client. Options:
    **false**: not selected
    **true**: selected
  policies.client.client_type.options.sc_type_harmony_os
    boolean    Whether to select the HarmonyOS client. Options:
    **false**: not selected
    **true**: selected
  policies.client.client_type.options.tc_type_all
    boolean    Whether to select all hardware terminals. Options:
    **false**: not selected
    **true**: selected
  policies.display.display_level
    string    Display level. Options:
    **LEVEL 1**
    **LEVEL 2**
    **LEVEL 3**
    **LEVEL 4** (default/recommended)
    **LEVEL 5**
  policies.display.options.display_bandwidth
    integer    Bandwidth (kbit/s). The value ranges from 256 to 25,000. Default: **20,000**
  policies.display.options.frame_rate
    integer    Frame rate (FPS). The value ranges from 1 to 60. Default: **25**
  policies.display.options.video_frame_rate
    integer    Video frame rate (FPS). The value ranges from 1 to 60. Default: **30**
  policies.display.options.min_image_cache
    integer    Minimum capacity for image cache (MB). The value ranges from 0 to 300. Default: **200**
  policies.display.options.smoothing_factor
    integer    Lossy compression recognition threshold. The value ranges from 0 to 255. Default: **60**
  policies.display.options.lossless_compression_mode
    string    Lossless compression. Options:
    **Basic Compression**
    **Deep Compression**
  policies.display.options.deep_compression_options.deep_compression_level
    string    Deep compression level. Options:
    **Compression grade 0**
    **Compression grade 1**
    **Compression grade 2**
    **Compression grade 3**
    **Compression grade 4**
    **Compression grade 5**
    **Compression grade 6**
    **Compression grade 7**
    **Compression grade 8**
    **Compression grade 9**
  policies.display.options.lossy_compression_quality
    integer    Lossy compression quality. The value ranges from 20 to 100. Default: **85**
  policies.display.options.color_enhancement_enable
    boolean    Whether to enable color enhancement for office work. Options:
    **false**: disable;
    **true**: enable
  policies.display.options.quality_bandwidth_first
    string    Quality/Bandwidth first. Options:
    **Quality First**
    **Bandwidth First**
  policies.display.options.video_bit_rate_options.average_video_bit_rate
    integer    Average video bitrate (kbit/s). The value ranges from 256 to 100,000. Default: **18,000**
  policies.display.options.peak_video_bit_rate
    integer    Peak video bitrate (kbit/s). The value ranges from 256 to 100,000. Default: **18,000**
  policies.display.options.video_quality_options.average_video_quality
    integer    Average video quality. The value ranges from 5 to 59. Default: **15**
  policies.display.options.video_quality_options.lowest_video_quality
    integer    Lowest video quality. The value ranges from 5 to 69. Default: **25**
  policies.display.options.video_quality_options.highest_video_quality
    integer    Highest video quality. The value ranges from 1 to 59. Default: **7**
  policies.display.options.gop_size
    integer    GOP size. The value ranges from 0 to 65535. Default: **100**
  policies.display.options.encoding_preset
    string    Encoding preset. Options:
    **Preset 1**
    **Preset 2**
    **Preset 3**
    **Preset 4**
    **Preset 5**
    **Preset 6**
    **Preset 7**
  policies.display.rendering_acceleration_enable
    boolean    Whether to enable rendering acceleration. Options:
    **false**: disable;
    **true**: enable
  policies.display.rendering_acceleration_options.video_acceleration_enhancement_enable
    boolean    Whether to enable video acceleration enhancement. Options:
    **false**: disable;
    **true**: enable
  policies.display.rendering_acceleration_options.video_optimization_enable
    boolean    Whether to enable video scene optimization. Options:
    **false**: disable;
    **true**: enable
  policies.display.rendering_acceleration_options.gpu_color_optimization_enable
    boolean    Whether to enable GPU color optimization. Options:
    **false**: disable;
    **true**: enable
  policies.display.rendering_acceleration_options.video_recognition_threshold
    integer    Video recognition threshold. The value ranges from 0 to 500. Default: **10**
  policies.display.rendering_acceleration_options.frame_rate_statistical_length
    integer    Frame rate statistical length. The value ranges from 2 to 100. Default: **4**
  policies.display.rendering_acceleration_options.image_quality_threshold
    integer    Image quality threshold. The value ranges from 0 to 100. Default: **0**
  policies.display.rendering_acceleration_options.refresh_frequency_threshold
    integer    Refresh frequency threshold. The value ranges from 1 to 100. Default: **3**
  policies.display.rendering_acceleration_options.exiting_video_area_threshold
    integer    Threshold of exiting the video area. The value ranges from 0 to 100. Default: **8**
  policies.display.rendering_acceleration_options.min_video_width
    integer    Minimum video width. The value ranges from 0 to 1,280. Default: **191**
  policies.display.rendering_acceleration_options.min_video_length
    integer    Minimum video height. The value ranges from 0 to 1,280. Default: **191**
  policies.display.rendering_acceleration_options.single_frame_natural_percentage
    string    Threshold of the single-frame natural image block percentage. The value ranges from 0.000001 to 1. Default: **0.3**
  policies.display.rendering_acceleration_options.cyclical_natural_images_number
    integer    Threshold of cyclical natural image quantity percentage. The value ranges from 0 to 100. Default: **2**
  policies.display.rendering_acceleration_options.non_natural_image_percentage
    string    Threshold of the non-natural image area percentage. The value ranges from 0.000001 to 1. Default: **0.85**
  policies.display.rendering_acceleration_options.non_natural_images_number
    integer    Threshold of non-natural image quantity percentage. The value ranges from 0 to 100. Default: **25**
  policies.display.adaptive_bitrate_control_enable
    boolean    Whether to enable adaptive bitrate. Options:
    **false**: disable;
    **true**: enable
  policies.display.adaptive_bitrate_control_options.peak_bandwidth_suppression_enable
    boolean    Whether to enable peak bandwidth suppression. Options:
    **false**: disable;
    **true**: enable
  policies.display.adaptive_bitrate_control_options.expected_average_network_latency
    integer    Expected average network latency, in millisecond. The value ranges from 1 to 2,000. Default: **160**
  policies.display.adaptive_bitrate_control_options.network_latency_threshold1
    integer    Network latency threshold 1 (ms). The value ranges from 1 to 2,000. Default: **160**
  policies.display.adaptive_bitrate_control_options.network_latency_threshold2
    integer    Network latency threshold 2 (ms). The value ranges from 1 to 2,000. Default: **300**
  policies.display.adaptive_bitrate_control_options.min_dynamic_frame_rate
    integer    Minimum dynamic frame rate (FPS). The value ranges from 1 to 60. Default: **17**
  policies.display.adaptive_bitrate_control_options.min_dynamic_frame_rate_lv1
    integer    Minimum dynamic frame rate level 1 (FPS). The value ranges from 1 to 60. Default: **17**
  policies.display.adaptive_bitrate_control_options.min_dynamic_frame_rate_lv2
    integer    Minimum dynamic frame rate level 2 (FPS). The value ranges from 1 to 60. Default: **10**
  policies.display.adaptive_bitrate_control_options.rtt_threshold
    integer    Frame rate control parameter 1. The value ranges from 0 to 1,000. Default: **20**
  policies.display.adaptive_bitrate_control_options.min_add_framerate
    integer    Frame rate control parameter 2. The value ranges from 0 to 120. Default: **8**
  policies.display.adaptive_bitrate_control_options.max_add_framerate
    integer    Frame rate control parameter 3. The value ranges from 0 to 120. Default: **20**
  policies.display.adaptive_bitrate_control_options.sub_framerate
    integer    Frame rate control parameter 4. The value ranges from 0 to 120. Default: **25**
  policies.display.adaptive_bitrate_control_options.adaptive_bandwidth_lower_limit
    integer    Adaptive bandwidth lower limit, in kbit/s. The value ranges from 100 to 20,000. Default: **500**
  policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_lower_limit
    integer    Lower limit of adaptive lossy compression quality. The value ranges from 1 to 100. Default: **60**
  policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_upper_limit
    integer    Upper limit of adaptive lossy compression quality. The value ranges from 1 to 100. Default: **85**
  policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_increase_limit
    integer    Increase limit of adaptive lossy compression quality. The value ranges from 1 to 100. Default: **5**
  policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_decrease_limit
    integer    Decrease limit of adaptive lossy compression quality. The value ranges from 1 to 100. Default: **10**
  policies.display.adaptive_bitrate_control_options.adaptive_average_quality_lower_limit
    integer    Lower limit of adaptive average video quality. The value ranges from 5 to 50. Default: **15**
  policies.display.adaptive_bitrate_control_options.adaptive_average_quality_upper_limit
    integer    Upper limit of adaptive average video quality. The value ranges from 5 to 50. Default: **25**
  policies.display.adaptive_bitrate_control_options.adaptive_average_quality_increase_limit
    integer    Increase limit of adaptive average video quality. The value ranges from 1 to 50. Default: **3**
  policies.display.adaptive_bitrate_control_options.adaptive_average_quality_decrease_limit
    integer    Decrease limit of adaptive average video quality. The value ranges from 1 to 50. Default: **1**
  policies.display.adaptive_bitrate_control_options.adaptive_min_quality_lower_limit
    integer    Lower limit of adaptive minimum video quality. The value ranges from 5 to 69. Default: **25**
  policies.display.adaptive_bitrate_control_options.adaptive_min_quality_upper_limit
    integer    Upper limit of adaptive minimum video quality. The value ranges from 5 to 69. Default: **30**
  policies.display.adaptive_bitrate_control_options.adaptive_min_quality_increase_limit
    integer    Increase limit of adaptive minimum video quality. The value ranges from 1 to 50. Default: **3**
  policies.display.adaptive_bitrate_control_options.adaptive_min_quality_decrease_limit
    integer    Decrease limit of adaptive minimum video quality. The value ranges from 1 to 50. Default: **1**
  policies.display.video_card_memory_size
    integer    GPU card cache (MB). The value ranges from 0 to 64. Default: **64**
  policies.display.configuration1_enable
    boolean    Whether to enable configuration item 1. Options:
    **false**: disable;
    **true**: enable
  policies.display.driver_delegation_mode_enable
    boolean    Whether to enable driver delegation. Options:
    **false**: disable;
    **true**: enable
  policies.display.driver_delegation_latency
    integer    Driver delegation latency (x 30 ms). The value ranges from 1 to 100. Default: **80**
  policies.display.video_latency
    integer    Driver delegation video latency (x 30 ms). The value ranges from 1 to 100. Default: **80**
  policies.display.change_resolution_vm
    boolean    Whether to enable resolution change. Options:
    **false**: disable;
    **true**: enable
  policies.display.application_recognition
    string    Application recognition. A maximum of 1,024 characters are allowed.
  policies.display.duplicate_display_enable
    boolean    Duplicate display. Options:
    **false**: disable;
    **true**: enable
  policies.display.default_mapping_order
    string    Default screen mapping sequence. Default: **1, 2, 3, 4**
  policies.display.duplicate_display_mode
    string    Duplicate display mode. Options:
    **One-to-One**: Only one channel is supported.
    **One-to-Many**: Multiple channels are supported.
  policies.file_and_clipboard.file_redirection.redirection_mode
    string    File redirection. Options:
    **DISABLED** (default)
    **READ_ONLY**
    **READ_AND_WRITE**
  policies.file_and_clipboard.file_redirection.options.fluid_control_switch_enable
    boolean    Whether to enable rate limit. Options:
    **false**: disable;
    **true**: enable
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.good_network_latency
    integer    Good network latency threshold (ms). The value ranges from 1 to 1,000. Default: **30**
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.normal_network_latency
    integer    Normal network latency threshold (ms). The value ranges from 1 to 1,000. Default: **70**
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.poor_network_latency
    integer    Poor network latency threshold (ms). The value ranges from 1 to 1,000. Default: **100**
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.reducing_step
    integer    Reducing step (KB). The value ranges from 1 to 100. Default: **20**
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.slow_increasing_step
    integer    Slow increasing step (KB). The value ranges from 1 to 100. Default: **10**
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.quick_increasing_step
    integer    Quick increasing step (KB). The value ranges from 1 to 100. Default: **20**
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.start_speed
    integer    Initial transmission speed (KB/s). The value ranges from 1 to 10,240. Default: **1,024**
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_block_size
    integer    Speed test block size (KB). The value ranges from 64 to 1,024. Default: **64**
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_time_gap
    integer    Speed test block interval (ms). The value ranges from 1,000 to 100,000. Default: **10,000**
  policies.file_and_clipboard.file_redirection.options.compression_switch_enable
    boolean    Whether to enable compression. Options:
    **false**: disable;
    **true**: enable
  policies.file_and_clipboard.file_redirection.options.compression_switch_options.compression_threshold
    integer    Compression threshold (byte). The value ranges from 0 to 10,240. Default: **512**
  policies.file_and_clipboard.file_redirection.options.compression_switch_options.minimum_compression_rate
    integer    Minimum compression rate. The value ranges from 0 to 1,000. Default: **900**
  policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_enable
    boolean    Whether to enable the function of setting the file size in Linux. Options:
    **false**: disable;
    **true**: enable
  policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_options.linux_file_size_supported_threshold
    integer    File size threshold in Linux (byte). The value ranges from 0 to 4,096. Default: **100**
  policies.file_and_clipboard.file_redirection.options.linux_root_mount_switch_enable
    boolean    Whether to enable root directory mount in Linux. Options:
    **false**: disable;
    **true**: enable
  policies.file_and_clipboard.file_redirection.options.linux_root_dir_list
    string    Mount path of the Linux root directory. Default: **\var\log**
  policies.file_and_clipboard.file_redirection.options.linux_file_mount_path
    string    Mount path of the Linux file system. Default: **\media|\Volumes|\swdb\mnt|\home|\storage|\tmp|\run\media**
  policies.file_and_clipboard.file_redirection.options.linux_fixed_drive_file_system_format
    string    Linux fixed driver file system format.
  policies.file_and_clipboard.file_redirection.options.linux_removable_drive_file_system_format
    string    Linux removable driver file system format. Default: **vfat|ntfs|msdos|fuseblk|sdcardfs|exfat|fuse.fdredir|lifs**
  policies.file_and_clipboard.file_redirection.options.linux_cdrom_drive_file_system_format
    string    Linux CD-ROM driver file system format. Default: **cd9660|iso9660|udf**
  policies.file_and_clipboard.file_redirection.options.linux_network_drive_file_system_format
    string    Linux network driver file system format. Default: **smbfs|afpfs|cifs**
  policies.file_and_clipboard.file_redirection.options.path_separator
    string    Path separator. Default: **|**
  policies.file_and_clipboard.file_redirection.options.fixed_drive_enable
    boolean    Whether to enable fixed drivers (such as local disks). Options:
    **false**: disable;
    **true**: enable
  policies.file_and_clipboard.file_redirection.options.removable_drive_enable
    boolean    Whether to enable removable drivers (such as USB flash drives). Options:
    **false**: disable;
    **true**: enable
  policies.file_and_clipboard.file_redirection.options.cd_rom_drive_enable
    boolean    Whether to enable CD-ROM drivers. Options:
    **false**: disable;
    **true**: enable
  policies.file_and_clipboard.file_redirection.options.network_drive_enable
    boolean    Whether to enable network drivers. Options:
    **false**: disable;
    **true**: enable
  policies.file_and_clipboard.file_redirection.vm_send_file_client
    boolean    Whether to enable the function of sending files from the VM to the client. Options:
    **false**: disable;
    **true**: enable
  policies.file_and_clipboard.file_redirection.redirection_send_file_options.read_write_speed
    integer    Read/Write speed (kbit/s). The value ranges from 0 to 2147483647. Default: **0**
  policies.file_and_clipboard.clip_length_limit_flag_c2s
    boolean    Clipboard length.
  policies.file_and_clipboard.clip_length_limit_c2s
    integer    Client clipboard length.
  policies.file_and_clipboard.clip_length_limit_flag_s2c
    boolean    Clipboard length.
  policies.file_and_clipboard.clip_length_limit_s2c
    integer    Client clipboard length.
  policies.file_and_clipboard.fd_mobile_client_redir_enable
    boolean    Whether to enable mobile client file redirection. Options:
    **false**: disable;
    **true**: enable
  policies.file_and_clipboard.clipboard_redirection
    string    Clipboard redirection. Options:
    **DISABLED** (default)
    **SERVER_TO_CLIENT_ENABLED** (from the server to the client)
    **CLIENT_TO_SERVER_ENABLED** (from the client to the server)
    **TWO_WAY_ENABLED** (two-way)
  policies.file_and_clipboard.clipboard_redirection_options.rich_text_redirection_enable
    boolean    Whether to enable clipboard rich text redirection. Options:
    **false**: disable;
    **true**: enable
  policies.file_and_clipboard.clipboard_redirection_options.clipboard_file_redirection_enable
    boolean    Whether to enable clipboard file redirection. Options:
    **false**: disable;
    **true**: enable
  policies.session.vdi.auto_lock_enable
    boolean    Whether to enable automatic screen locking. Options: **false**: disable; **true**: enable
  policies.session.vdi.auto_lock_options.auto_lock_minutes
    integer    Time before screen locking, in minute. The value ranges from 3 to 86,400. Default: **10**
  policies.session.vdi.auto_lock_options.auto_disconnect
    string    Automatic disconnection or logout. Options: **AUTO_DISCONNECT** (automatic disconnection); **AUTO_LOGOUT** (automatic logout); **DISABLED** (disabled); **AUTO_RESTART** (default, automatic restart); **AUTO_STOP** (automatic shutdown); **HIBERNATE** (hibernation)
  policies.session.vdi.auto_lock_options.options.auto_disconnect_minutes
    integer    Time before disconnection or logout, in minute. The value ranges from 1 to 86,400. Default: **1,440**
  policies.session.vdi.disconnect_logout_enable
    integer    Whether to enable automatic logout upon disconnection. Options: **0**: disable; **1**: enable
  policies.session.vdi.disconnect_logout_options.disconnect_logout_minutes
    integer    Time before automatic logout upon disconnection, in minute. The value ranges from 3 to 86,400. Default: **10**
  policies.session.vdi.disconnect_hibernate_enable
    boolean    Whether to enable automatic logout upon disconnection. Options: **0**: disable; **1**: enable
  policies.session.vdi.disconnect_hibernate_options.disconnect_hibernate_minutes
    integer    Hibernation duration upon disconnection.
  policies.session.vdi.no_operation_hibernate_enable
    boolean    Whether to enable automatic logout upon disconnection. Options: **0**: disable; **1**: enable
  policies.session.vdi.no_operation_hibernate_options.no_operation_hibernate_minutes
    integer    Policy group ID.
  policies.session.vdi.ignore_power_status
    boolean    Force power management.
  policies.session.self_help_console
    boolean    Whether to enable preemption login to the self-help console. Options: **false**: disable; **true**: enable
  policies.session.disconnect_on_lock_flag
    boolean    Whether to disconnect after the screen is locked.
  policies.session.auto_lock_start_time
    string    Time when the lock starts to take effect. The format is hh:mm:ss.
  policies.session.auto_lock_end_time
    string    Time when locking takes effect. The format is hh:mm:ss.
  policies.session.is_lock_screen_on_disconnect
    boolean    Whether the screen is locked upon disconnection.
  policies.virtual_channel.virtual_channel_control_enable
    boolean    Whether to enable the virtual channel policy. Options: **false**: disable; **true**: enable
  policies.virtual_channel.options.custom_virtual_channel_name
    string    Custom registered virtual channel name. Currently, only ASCII characters are supported. The value can contain a maximum of 65,535 characters.
  policies.virtual_channel.options.virtual_channel_plugin_details
    string    Virtual channel download details (Base64-encrypted). Before encryption, only ASCII characters are supported. The value can contain a maximum of 65,535 characters.
  policies.virtual_channel.options.third_party_plugin_name
    string    Third-party plug-in name. The value can contain a maximum of 65,535 characters.
  policies.watermark.watermark_enable
    boolean    Indicates whether to enable the watermark policy. Options: **false**: disable; **true**: enable
  policies.watermark.options.show_style
    string    Display mode. Options: **FIXED** (fixed position); **RANDOM** (random motion)
  policies.watermark.options.color
    string    Color. Format: **RRGGBB**. Default: **2a2a2a**
  policies.watermark.options.font_size
    integer    Font size. The value ranges from 1 to 200. Default: **30**
  policies.watermark.options.opacity_setting
    string    Opacity (%). The value ranges from 0 to 100. Default: **12.5**
  policies.watermark.options.content_item_count
    integer    Number of watermarks. The value ranges from 1 to 30. Default: **1**
  policies.watermark.options.display_format
    string    Watermark content display format.
  policies.watermark.options.lean
    integer    Tilt. The value ranges from –90 to 90. Default: **–45**
  policies.watermark.options.content_customized
    string    Custom content, which cannot contain special characters such as >.
  policies.watermark.options.content_color
    string    Content color.
  policies.watermark.options.watermark_security_access
    boolean    Whether to enable the security-first mode.
  policies.watermark.options.user_extend_info_switch
    boolean    Whether to enable extended user information. **false**: disable; **true**: enable
  policies.watermark.options.user_extend_info
    string    Extended user information.
  policies.keyboard_mouse.mouse_feedback
    string    VM mouse device feedback. Options:
    **SELFADAPTION**: adaptive mouse device feedback
    **FORCE**: forcible mouse device feedback
    **CLOSE**: no mouse device feedback
  policies.keyboard_mouse.mouse_simulation_mode
    string    VM mouse device simulation mode. Options:
    **ABSOLUTE_POSITION**: absolute position simulation
    **RELATIVE_POSITION**: relative position simulation
  policies.keyboard_mouse.external_cursor_feedback
    boolean    Whether to enable VM external cursor feedback. Options:
    **false**: disable;
    **true**: enable
  policies.keyboard_mouse.selfhelp_console_enable
    boolean    Whether to enable preemption login to the self-help console. Options:
    **false**: disable;
    **true**: enable
  policies.keyboard_mouse.client_mouse_send_interval
    integer    Interval for sending mouse device operations on the client. The value ranges from 1 to 30. Default: **30**
  policies.keyboard_mouse.windows_client_keyboard_mode
    string    Windows client keyboard mode. Options:
    **GLOBAL**: global mode for Windows client keyboards (default)
    **WINDOW**: windowed mode for for Windows client keyboards
  policies.keyboard_mouse.windows_client_mouse_mode
    string    Windows client mouse device mode. Options:
    **GLOBAL**: global mode for Windows client mouse devices
    **WINDOW**: windowed mode for Windows client mouse devices (default)
  policies.keyboard_mouse.linux_client_keyboard_mode
    string    Linux client keyboard mode. Options:
    **EVENT**: event mode for Linux client keyboards (default)
    **GRAPH**: graphics mode for Linux client keyboards
  policies.keyboard_mouse.linux_client_mouse_mode
    string    Linux client mouse device mode. Options:
    **EVENT**: event mode for Linux client mouse devices (default)
    **GRAPH**: graphics mode for Linux client mouse devices
  policies.keyboard_mouse.special_keyboard
    boolean    Special keyboard. Options:
    **false**: disable;
    **true**: enable
  policies.keyboard_mouse.joy_stick_flag
    boolean    Joystick. Options:
    **false**: disable;
    **true**: enable
  policies.seamless.seamless_enable
    boolean    Whether to enable audio/video bypass. Options:
    **false**: disable;
    **true**: enable
  policies.seamless.options.seamless_apply_path
    string    Software path. A maximum of 1,000 characters are allowed.
  policies.personalized_data_mgmt.personalized_data_mgmt_path
    string    Personalized data management path.
  policies.personalized_data_mgmt.user_data_roaming_enable
    boolean    User data roaming.
  policies.personalized_data_mgmt.user_data_roaming_options.profile_streaming_enable
    boolean    Whether to enable profile streaming.
  policies.personalized_data_mgmt.user_data_roaming_options.roamed_files_local_path
    string    Local path of roamed files.
  policies.personalized_data_mgmt.user_data_roaming_options.exclude_folders_path
    string    Path of an excluded folder.
  policies.personalized_data_mgmt.user_data_roaming_options.roaming_registry_method
    string    Path of an excluded folder.
  policies.personalized_data_mgmt.user_data_roaming_options.roaming_registry_path
    string    Path of roaming registration.
  policies.personalized_data_mgmt.user_folder_redirection_enable
    boolean    Enables user folder redirection.
  policies.personalized_data_mgmt.user_folder_redirection_options.restore_local_directories_enable
    boolean    Enables the restoration of local directories.
  policies.personalized_data_mgmt.user_folder_redirection_options.appData_roaming_enale
    boolean    Enables application data roaming.
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_desktop
    boolean    Desktop redirection.
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_start_menu
    boolean    Start menu.
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_documents
    boolean    Document.
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_pictures
    boolean    Photo.
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_music
    boolean    Music.
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_videos
    boolean    Audio recording.
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_favorites
    boolean    Favorite.
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_contacts
    boolean    Audio recording.
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_downloads
    boolean    Download.
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_links
    boolean    Link
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_searches
    boolean    Search.
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_saved_games
    boolean    Game storage.
  policies.personalized_data_mgmt.logoff_delete_user_configuration
    boolean    Enables user folder redirection.
  policies.personalized_data_mgmt.network_drive_mapping_enable
    boolean    Enables user folder redirection.
  policies.personalized_data_mgmt.network_drive_mapping_options.network_drive_mapping_path
    string    Network drive mapping path.
  policies.personalized_data_mgmt.network_drive_mapping_options.drive_letter
    string    Path of an excluded folder.
  policies.custom.custom_configuration1_enable
    boolean    Whether to enable custom configuration.
  policies.custom.options.custom_configuration1_rule
    string    Custom configuration rule.
  policies.record_audit.enable
    boolean    Whether to enable screen recording audit. Options:
    **false**: disable;
    **true**: enable
  policies.record_audit.rules.rule.record_type
    string    Recording type. Options:
    **whole**: continuous screen recording
    **interval**: interval screen recording
    **userOperations**: screen recording by users
    **sessionMonitoring**: screen recording of the session lifecycle
  policies.record_audit.rules.rule.interval_record_start_time
    string    Start time of interval-based screen recording. This parameter is valid only when **interval** is used. The format is hh:mm.
  policies.record_audit.rules.rule.interval_record_end_time
    string    End time of interval-based screen recording. This parameter is valid only when **interval** is used. The format is hh:mm.
  policies.record_audit.rules.rule.op_type
    string    Operation triggering type. This parameter is valid only when **userOperations** is used. Options:
    **input**: Screen recording is started once the user enters content.
    **filecopy**: Screen recording is started once the user copies a file.
  policies.record_audit.rules.rule.audio_record
    boolean    Whether to enable audio recording. Options:
    **false**: disable;
    **true**: enable
  policies.record_audit.rules.rule.fps
    string    Recording frame rate. The value can be **2**, **5**, **10**, or **15**.
  policies.record_audit.rules.rule.duration
    string    Duration of a single video recording file, in minutes. The value can be **10**, **20**, **30**, or **60**.
  policies.record_audit.rules.rule.resolution
    string    Resolution settings. The value can be **720P**, **1080P**, or **original**.
  policies.record_audit.rules.rule.event_enable
    boolean    Whether to enable key event audit. Options:
    **false**: disabled
    **true**: enabled
  policies.record_audit.rules.rule.file_suffix
    string    File name extension. Use vertical bars (|) to separate multiple file name extensions.
  policies.record_audit.rules.rule.regit_paths
    string    Registry path. Use vertical bars (|) to separate multiple registry paths.
  policies.record_audit.rules.rule.app_filter_type
    string    Application filtering type, either **black** (blacklist) or **white** (whitelist).
  policies.record_audit.rules.rule.app_white_list
    string    Whether to enable or disable the application whitelist. If it is enabled, only the whitelisted applications are monitored.
  policies.record_audit.rules.rule.app_black_list
    string    Whether to enable or disable the application blacklist. Blacklisted applications will be ignored.
  policies.record_audit.storage_type
    string    Storage type. Options:
    **OBS**: OBS bucket
    **SFTP**: SFTP interconnection
  policies.record_audit.obs_bucket_source
    string    OBS bucket source. Options:
    **AUTO_CREATE**: automatically created
    **CREATED**: created
  policies.record_audit.obs_bucket_name
    string    OBS bucket name.
  policies.record_audit.retention_duration
    integer    Retention period of a screen recording file, in days. The value ranges from 1 to 180. **0** indicates that the file is retained permanently.
  policies.record_audit.reminder_frequency
    integer    Screen recording audit notification frequency (days/notification) during login. The value ranges from 1 to 30 days. The value **0** indicates that a notification is sent for each login.
  policies.cloud_storage.cloud_storage_enable
    boolean    Whether to enable cloud storage. The options are:
    **false**: disabled
    **true**: enabled
  policies.cloud_storage.options.cloud_storage_rule
    string    Disk mounting path. The value is in JSON format and cannot exceed 500000 characters.
  policies.user_profile.user_profile_enable
    boolean    Whether to enable the UPM configuration. The options are:
    **false**: disabled
    **true**: enabled
  policies.user_profile.options.user_profile_rule
    string    Content of a configuration item, in JSON format.
  policies.user_profile.options.redir_exclude_common_folders
    string    Common folders excluded, in JSON format.
  policies.user_profile.options.redir_exclude_copy0s
    string    Custom folders prohibited (copy base = 0, copy back = 0), in JSON format.
  policies.user_profile.options.redir_exclude_copy1s
    string    Custom folders prohibited (copy base = 0, copy back = 1), in JSON format.
  policies.user_profile.options.redir_exclude_copy2s
    string    Custom folders prohibited (copy base = 1, copy back = 0), in JSON format.
  policies.user_profile.options.redir_exclude_copy3s
    string    Custom folders prohibited (copy base = 1, copy back = 1), in JSON format.
  policies.user_profile.options.redir_exclude_includes
    string    Custom folders allowed, in JSON format.
  policies.domain_control.default_enabled
    boolean    Default switch.
  policies.domain_control.domain_rules
    string    Domain name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policies": {
    "audio": {
      "audio_redirection_enable": true,
      "audio_transmission_mode": "Reliable Transmission",
      "play_agc": "Disable AGC",
      "play_amplitude_threshold": "4096",
      "play_classification": "Music Play",
      "play_crc": "Disable CRC",
      "play_delay_threshold": "240",
      "play_denoising": "Disable Denoising",
      "play_device_mode": "Play Device In Shared Mode",
      "play_prefill_data": "Do Not Prefill Data",
      "play_quality": "Middle",
      "play_redirection_enable": true,
      "play_volume": "Do Not Set Volume",
      "play_volume_ratio": "Do Not Set Volume Ratio",
      "record_agc": "Disable AGC",
      "record_amplitude_threshold": "4096",
      "record_classification": "Speech Call",
      "record_crc": "Disable CRC",
      "record_delay_threshold": "200",
      "record_denoising": "-25",
      "record_device_mode": "Record Device In Shared Mode",
      "record_quality": "Middle",
      "record_redirection_enable": true,
      "record_volume": "100",
      "record_volume_ratio": "Do Not Set Volume Ratio"
    },
    "client": {
      "autoclose_monitor_after_locked": false,
      "autoclose_monitor_options": {
        "autoclose_monitor_wait_time": 300
      },
      "automatic_reconnection_interval": 5,
      "client_machine_join_domain": true,
      "client_type": {
        "client_type_limit": true,
        "options": {
          "sc_type_android": true,
          "sc_type_h5": true,
          "sc_type_harmony_os": true,
          "sc_type_ios": true,
          "sc_type_linux": true,
          "sc_type_mac": true,
          "sc_type_window": true,
          "tc_type_all": true
        }
      },
      "forbid_screen_capture": false,
      "session_persistence_time": 180
    },
    "custom": {
      "custom_configuration1_enable": false,
      "options": {
        "custom_configuration1_rule": "string"
      }
    },
    "display": {
      "adaptive_bitrate_control_enable": false,
      "adaptive_bitrate_control_options": {
        "adaptive_average_quality_decrease_limit": 1,
        "adaptive_average_quality_increase_limit": 3,
        "adaptive_average_quality_lower_limit": 15,
        "adaptive_average_quality_upper_limit": 25,
        "adaptive_bandwidth_lower_limit": 500,
        "adaptive_compression_quality_decrease_limit": 10,
        "adaptive_compression_quality_increase_limit": 5,
        "adaptive_compression_quality_lower_limit": 60,
        "adaptive_compression_quality_upper_limit": 85,
        "adaptive_min_quality_decrease_limit": 1,
        "adaptive_min_quality_increase_limit": 3,
        "adaptive_min_quality_lower_limit": 25,
        "adaptive_min_quality_upper_limit": 30,
        "expected_average_network_latency": 160,
        "max_add_framerate": 20,
        "min_add_framerate": 8,
        "min_dynamic_frame_rate": 17,
        "min_dynamic_frame_rate_lv1": 17,
        "min_dynamic_frame_rate_lv2": 10,
        "network_latency_threshold1": 160,
        "network_latency_threshold2": 300,
        "peak_bandwidth_suppression_enable": false,
        "rtt_threshold": 20,
        "sub_framerate": 25
      },
      "application_recognition": "string",
      "change_resolution_vm": false,
      "configuration1_enable": false,
      "default_mapping_order": "1,2,3,4",
      "display_level": "LEVEL4",
      "driver_delegation_latency": 80,
      "driver_delegation_mode_enable": false,
      "duplicate_display_enable": false,
      "duplicate_display_mode": "One-to-One",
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
        "cyclical_natural_images_number": 2,
        "exiting_video_area_threshold": 8,
        "frame_rate_statistical_length": 4,
        "gpu_color_optimization_enable": false,
        "image_quality_threshold": 0,
        "min_video_length": 191,
        "min_video_width": 191,
        "non_natural_image_percentage": "0.85",
        "non_natural_images_number": 25,
        "refresh_frequency_threshold": 3,
        "single_frame_natural_percentage": "0.3",
        "video_acceleration_enhancement_enable": true,
        "video_optimization_enable": false,
        "video_recognition_threshold": 10
      },
      "video_card_memory_size": 64,
      "video_latency": 80
    },
    "file_and_clipboard": {
      "clip_length_limit_c2s": 180,
      "clip_length_limit_flag_c2s": true,
      "clip_length_limit_flag_s2c": true,
      "clip_length_limit_s2c": 180,
      "clipboard_redirection": "DISABLED",
      "clipboard_redirection_options": {
        "clipboard_file_redirection_enable": true,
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
          "linux_file_mount_path": "\\\\media|\\\\Volumes|\\\\swdb\\\\mnt|\\\\home|\\\\storage|\\\\tmp|\\\\run\\\\media",
          "linux_file_size_supported_enable": true,
          "linux_file_size_supported_options": {
            "linux_file_size_supported_threshold": 100
          },
          "linux_fixed_drive_file_system_format": "string",
          "linux_network_drive_file_system_format": "smbfs|afpfs|cifs",
          "linux_removable_drive_file_system_format": "vfat|ntfs|msdos|fuseblk|sdcardfs|exfat|fuse.fdredir|lifs",
          "linux_root_dir_list": "\\\\var\\\\log",
          "linux_root_mount_switch_enable": true,
          "network_drive_enable": true,
          "path_separator": "|",
          "removable_drive_enable": true
        },
        "redirection_mode": "DISABLED",
        "redirection_send_file_options": {
          "read_write_speed": 0
        },
        "vm_send_file_client": true
      }
    },
    "keyboard_mouse": {
      "client_mouse_send_interval": 30,
      "external_cursor_feedback": false,
      "joy_stick_flag": false,
      "linux_client_keyboard_mode": "EVENT",
      "linux_client_mouse_mode": "EVENT",
      "mouse_feedback": "SELFADAPTION",
      "mouse_simulation_mode": "ABSOLUTE_POSITION",
      "selfhelp_console_enable": true,
      "special_keyboard": false,
      "windows_client_keyboard_mode": "GLOBAL",
      "windows_client_mouse_mode": "WINDOW"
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
        "hid_redirection": {
          "hid_redirection_enable": false,
          "options": {
            "hid_redirection_customization_policy": "string"
          }
        },
        "image_compression_level": "medium",
        "printer_redirection": {
          "options": {
            "mobile_printer_enable": false,
            "network_redirect_printer_enable": false,
            "print_data_compression_mode": false,
            "sync_client_default_printer_enable": true,
            "universal_printer_driver": "Default"
          },
          "printer_enable": true
        },
        "session_printer": {
          "options": {
            "session_printer_customization_policy": "string"
          },
          "session_printer_enable": false
        },
        "twain_redirection_enable": true
      },
      "driver_interface_redirection": {
        "api_redir_driver_list": "string"
      },
      "parallel_port_redirection": {
        "parallel_port_enable": false
      },
      "serial_port_redirection": {
        "options": {
          "auto_connect_enable": false
        },
        "serial_port_enable": false
      },
      "usb_custom_policy_debug": "string",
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
          "usb_redirection_customization_policy": "string",
          "usb_redirection_mode": "Common mode",
          "usb_smart_card_enable": true,
          "usb_storage_enable": false,
          "usb_video_enable": true,
          "wireless_devices_enable": false
        },
        "usb_enable": true
      }
    },
    "personalized_data_mgmt": {
      "logoff_delete_user_configuration": false,
      "network_drive_mapping_enable": false,
      "network_drive_mapping_options": {
        "drive_letter": "string",
        "network_drive_mapping_path": "string"
      },
      "personalized_data_mgmt_path": "string",
      "user_data_roaming_enable": false,
      "user_data_roaming_options": {
        "exclude_folders_path": "string",
        "profile_streaming_enable": false,
        "roamed_files_local_path": "string",
        "roaming_registry_method": "string",
        "roaming_registry_path": "string"
      },
      "user_folder_redirection_enable": false,
      "user_folder_redirection_options": {
        "appData_roaming_enale": false,
        "redirec_contacts": false,
        "redirec_desktop": false,
        "redirec_documents": false,
        "redirec_downloads": false,
        "redirec_favorites": false,
        "redirec_links": false,
        "redirec_music": false,
        "redirec_pictures": false,
        "redirec_saved_games": false,
        "redirec_searches": false,
        "redirec_start_menu": false,
        "redirec_videos": false,
        "restore_local_directories_enable": false
      }
    },
    "record_audit": {
      "enable": true,
      "rules": {
        "rule": {
          "audio_record": true,
          "duration": 0,
          "fps": 0,
          "interval_record_end_time": "string",
          "interval_record_start_time": "string",
          "op_type": "string",
          "record_type": "string",
          "resolution": "string"
        }
      }
    },
    "seamless": {
      "options": {
        "seamless_apply_path": "string"
      },
      "seamless_enable": false
    },
    "session": {
      "auto_lock_end_time": "23:59:59",
      "auto_lock_start_time": "00:00:00",
      "disconnect_on_lock_flag": false,
      "is_lock_screen_on_disconnect": true,
      "self_help_console": true,
      "vdi": {
        "auto_lock_enable": true,
        "auto_lock_options": {
          "auto_disconnect": "DISABLED",
          "auto_lock_minutes": 10,
          "options": {
            "auto_disconnect_minutes": 1440
          }
        },
        "disconnect_hibernate_enable": false,
        "disconnect_hibernate_options": {
          "disconnect_hibernate_minutes": 0
        },
        "disconnect_logout_enable": 0,
        "disconnect_logout_options": {
          "disconnect_logout_minutes": 10
        },
        "ignore_power_status": false,
        "no_operation_hibernate_enable": false,
        "no_operation_hibernate_options": {
          "no_operation_hibernate_minutes": 0
        }
      }
    },
    "virtual_channel": {
      "options": {
        "custom_virtual_channel_name": "string",
        "third_party_plugin_name": "string",
        "virtual_channel_plugin_details": "string"
      },
      "virtual_channel_control_enable": false
    },
    "watermark": {
      "options": {
        "color": "2a2a2a",
        "content_color": 522857002,
        "content_customized": "string",
        "content_item_count": 1,
        "display_format": "{\"AlignMode\":\"left\",\"DateTimeFormat\":\"DT\",\"DateFormat\":\"yyyy-mm-dd\",\"TimeFormat\":\"hh:mm:ss\",\"RepeatCount\":2,\"RepeatInterval\":10,\"DisplayFormat\":{\"Content1\":\"CustomContent\",\"Interval1\":\"n\",\"Content2\":\"UserName\",\"Interval2\":\"4\",\"Content3\":\"DateTime\"}}",
        "font_size": 30,
        "lean": -45,
        "opacity_setting": "12.5",
        "show_style": "RANDOM",
        "user_extend_info": "string",
        "user_extend_info_switch": false,
        "watermark_security_access": false
      },
      "watermark_enable": false
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
