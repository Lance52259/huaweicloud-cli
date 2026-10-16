# ShowPolicyGroup

根据策略组ID查询策略组详细信息，包含策略信息以及应用对象信息。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/policy-groups/{{policy_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_group_id
    required    string    path    策略组id。
```

## 请求示例

```bash
hcloud WorkspaceApp ShowPolicyGroup --cli-profile=profileName --project_id=value --policy_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_group.id
    string    策略组的唯一标识。
  policy_group.name
    string    策略组名称。
  policy_group.priority
    integer    优先级。
  policy_group.description
    string    服务器组描述。
  policy_group.targets.[N].target_id
    string    对象ID。
  policy_group.targets.[N].target_name
    string    对象名称。
  policy_group.targets.[N].target_type
    string    对象类型。
    - USER：表示用户。
      target_id：为用户ID。
      target_name：为用户name。
    - USERGROUP：表示用户组。
      target_id：为用户组ID。
      target_name：为用户组name。
    - APPGROUP：应用组。
      target_id：应用组id。
      target_name：应用组名称。
    - OU：组织单元。
      target_id：OUID。
      target_name：OU名称。
    - ALL：表示所有。
      target_id：default-apply-all-targets。
      target_name：All-Targets。
  policy_group.policies.peripherals.usb_port_redirection.usb_enable
    boolean    是否开启USB端口重定向。取值为：
    - false：表示关闭。
    - true：表示开启。
  policy_group.policies.peripherals.usb_port_redirection.options.usb_image_enable
    boolean    是否开启图像设备（如: 扫描仪）。取值为：
    - false：表示关闭。
    - true：表示开启。
  policy_group.policies.peripherals.usb_port_redirection.options.usb_video_enable
    boolean    是否开启视频设备（如: 摄像头）。取值为：
    - false：表示关闭。
    - true：表示开启。
  policy_group.policies.peripherals.usb_port_redirection.options.usb_printer_enable
    boolean    是否开启打印设备（如: 打印机）。取值为：
    - false：表示关闭。
    - true：表示开启。
  policy_group.policies.peripherals.usb_port_redirection.options.usb_storage_enable
    boolean    是否开启存储设备（如: U盘）。取值为：
    - false：表示关闭。
    - true：表示开启。
  policy_group.policies.peripherals.usb_port_redirection.options.wireless_devices_enable
    boolean    是否开启无线设备（如：蓝牙）。取值为：
    - false：表示关闭。
    - true：表示开启。
  policy_group.policies.peripherals.usb_port_redirection.options.network_devices_enable
    boolean    是否开启网络设备（如：无线网卡）。取值为：
    - false：表示关闭。
    - true：表示开启。
  policy_group.policies.peripherals.usb_port_redirection.options.usb_smart_card_enable
    boolean    是否开启智能卡设备（如：Ukey）。取值为：
    - false：表示关闭。
    - true：表示开启。
  policy_group.policies.peripherals.usb_port_redirection.options.other_usb_devices_enable
    boolean    是否开启其他USB设备重定向。取值为：
    - false：表示关闭。
    - true：表示开启。
  policy_group.policies.peripherals.usb_port_redirection.options.usb_redirection_customization_policy
    string    USB端口重定向自定义策略。
  policy_group.policies.peripherals.usb_port_redirection.options.usb_redirection_mode
    string    USB 重定向模式。取值为：
    - Classical mode：经典模式。
    - Common mode：通用模式。
  policy_group.policies.peripherals.device_redirection.printer_redirection.printer_enable
    boolean    是否开启打印机设备重定向。取值为：
    - false：表示关闭。
    - true：表示开启。
  policy_group.policies.peripherals.device_redirection.printer_redirection.options.sync_client_default_printer_enable
    boolean    是否开启同步客户端默认打印机。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.peripherals.device_redirection.printer_redirection.options.universal_printer_driver
    string    通用打印机驱动。取值为：- Default：linux客户端选择Universal Printing- PS，windows客户端选择HDP XPSDrv Driver。- HDP XPSDrv Driver。- Universal Printing PCL 5。- Universal Printing PCL 6。- Universal Printing PS。
  policy_group.policies.peripherals.device_redirection.session_printer.session_printer_enable
    boolean    是否开启会话打印机。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.peripherals.device_redirection.session_printer.options.session_printer_customization_policy
    string    会话打印机自定义策略。
  policy_group.policies.peripherals.device_redirection.camera_redirection.video_compress_enable
    boolean    是否开启摄像头设备重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.peripherals.device_redirection.camera_redirection.options.camera_frame_rate
    integer    摄像头帧率（fps）。取值范围为[1-30]。默认：15。
  policy_group.policies.peripherals.device_redirection.camera_redirection.options.camera_max_width
    integer    摄像头最大宽度（pixel）。取值范围为[1-9999]。默认：3000。
  policy_group.policies.peripherals.device_redirection.camera_redirection.options.camera_max_heigth
    integer    摄像头最大高度（pixel）。取值范围为[1-9999]。默认：3000。
  policy_group.policies.peripherals.device_redirection.camera_redirection.options.camera_compression_method
    string    摄像头数据压缩方式。取值为：H.264。
  policy_group.policies.peripherals.device_redirection.twain_redirection_enable
    boolean    是否开启TWAIN设备重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.peripherals.device_redirection.image_compression_level
    string    图形压缩级别。取值为：
    - 不压缩：none。
    - 低（速度最快）：low。
    - 中（速度适中）：medium。
    - 高（速度最慢）：high。
    - 无损（无损压缩）：lossless。
    - 低损（低损压缩）：low-loss。
    - 中损（中损压缩）：medium-loss。
    - 高损（高损压缩）：high-loss。
  policy_group.policies.peripherals.usb_device_common.pcsc_smart_card_enable
    string    是否开启PC/SC智能卡重定向。取值为：
    Enable：表示已启动。
    Closed：表示已关闭。
    Disable：表示已禁用。
  policy_group.policies.peripherals.usb_device_common.common_options.remove_smart_card_disconnect_enable
    boolean    是否移除智能卡断开用户会话。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.peripherals.serial_port_redirection.serial_port_enable
    boolean    是否开启串口重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.peripherals.serial_port_redirection.options.auto_connect_enable
    boolean    是否自动连接客户端串口。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.audio.audio_redirection_enable
    boolean    是否开启音频重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.audio.play_redirection_enable
    boolean    是否开启播音重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.audio.play_classification
    string    播音场景。取值为：
    无损播音：LossLess。
    语音通话：Speech Call。
    音乐播音：Music Play。
    自动识别：Automatic Identification。
  policy_group.policies.audio.record_redirection_enable
    boolean    是否开启录音重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.audio.record_classification
    string    录音场景。取值为：
    无损录音：LossLess。
    语音通话：Speech Call。
    音乐录音：Music Record。
    自动识别：Automatic Identification。
  policy_group.policies.client.automatic_reconnection_interval
    integer    自动重连间隔（秒）。取值范围为[1-50]。默认：5。
  policy_group.policies.client.session_persistence_time
    integer    自动重连会话保持时长（秒）。取值范围为[0-180]。默认：180。
  policy_group.policies.client.forbid_screen_capture
    boolean    防截屏策略开关。
    false：表示关闭。
    true：表示开启。
  policy_group.policies.display.display_level
    string    显示级别。取值为：
    LEVEL1：表示等级1。
    LEVEL2：表示等级2。
    LEVEL3：表示等级3。
    LEVEL4：表示等级4（默认/推荐）。
    LEVEL5：表示等级5。
  policy_group.policies.display.options.display_bandwidth
    integer    带宽（Kbps）。取值范围为[256-25000]。默认：20000。
  policy_group.policies.display.options.frame_rate
    integer    帧率（fps）。取值范围为[1-60]。默认：25。
  policy_group.policies.display.options.video_frame_rate
    integer    视频帧率（fps）。取值范围为[1-60]。默认：30。
  policy_group.policies.display.options.min_image_cache
    integer    图像缓存最低容量（MB）。取值范围[0-300]，默认：200。
  policy_group.policies.display.options.smoothing_factor
    integer    有损压缩识别阈值。取值范围为[0-255]。默认：60。
  policy_group.policies.display.options.lossless_compression_mode
    string    无损压缩模式。取值为：
    Basic Compression：表示初级压缩。
    Deep Compression：表示深度压缩。
  policy_group.policies.display.options.deep_compression_options.deep_compression_level
    string    深度压缩级别。取值为：
    压缩级别0：Compression grade 0
    压缩级别1：Compression grade 1
    压缩级别2：Compression grade 2
    压缩级别3：Compression grade 3
    压缩级别4：Compression grade 4
    压缩级别5：Compression grade 5
    压缩级别6：Compression grade 6
    压缩级别7：Compression grade 7
    压缩级别8：Compression grade 8
    压缩级别9：Compression grade 9
  policy_group.policies.display.options.lossy_compression_quality
    integer    有损压缩质量。取值范围为[20-100]。默认：85。
  policy_group.policies.display.options.color_enhancement_enable
    boolean    办公场景色彩增强：取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.display.options.quality_bandwidth_first
    string    质量或带宽优先。取值为：
    Quality First：表示初级压缩。
    Bandwidth First：表示深度压缩。
  policy_group.policies.display.options.video_bit_rate_options.average_video_bit_rate
    integer    视频平均码率（Kbps）。取值范围为[256-100000]。默认：18000。
  policy_group.policies.display.options.peak_video_bit_rate
    integer    视频峰值码率（Kbps）。取值范围为[256-100000]。默认：18000。
  policy_group.policies.display.options.video_quality_options.average_video_quality
    integer    视频平均质量。取值范围为[5-59]。默认：15。
  policy_group.policies.display.options.video_quality_options.lowest_video_quality
    integer    视频最低质量。取值范围为[5-69]。默认：25。
  policy_group.policies.display.options.video_quality_options.highest_video_quality
    integer    视频最高质量。取值范围为[1-59]。默认：7。
  policy_group.policies.display.options.gop_size
    integer    GOP大小。取值范围为[0-65535]。默认：100。
  policy_group.policies.display.options.encoding_preset
    string    编码预置。取值为：
    预置1：Preset 1。
    预置2：Preset 2。
    预置3：Preset 3。
    预置4：Preset 4。
    预置5：Preset 5。
    预置6：Preset 6。
    预置7：Preset 7。
  policy_group.policies.display.rendering_acceleration_enable
    boolean    是否开启渲染加速。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.display.rendering_acceleration_options.video_acceleration_enhancement_enable
    boolean    视频加速增强配置。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.display.rendering_acceleration_options.video_optimization_enable
    boolean    是否开启视频场景优化。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.display.rendering_acceleration_options.gpu_color_optimization_enable
    boolean    是否开启GPU色彩优化。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.display.video_card_memory_size
    integer    显卡缓存（MB）。取值范围为[0-64]。默认：64。
  policy_group.policies.display.driver_delegation_mode_enable
    boolean    是否开启驱动托管模式。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.display.driver_delegation_latency
    integer    驱动托管延时（*30ms）。取值范围为[1-100]。默认：80。
  policy_group.policies.display.video_latency
    integer    驱动托管视频延时（*30ms）。取值范围为[1-100]。默认：80。
  policy_group.policies.display.change_resolution_vm
    boolean    计算机修改分辨率：取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.file_and_clipboard.bypass_in_remote_app_enable
    boolean    应用聚合场景下是否双向放通：取值为：
    false：表示不放通。
    true：表示放通。
  policy_group.policies.file_and_clipboard.file_redirection.redirection_mode
    string    文件重定向。取值为：
    DISABLED：表示禁用。（默认）
    READ_ONLY：表示只读。
    READ_AND_WRITE：表示读写。
  policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_switch_enable
    boolean    是否开启流控开关。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.good_network_latency
    integer    网络优的延时阈值（ms）。取值范围为[1-1000]。默认：30。
  policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.normal_network_latency
    integer    网络一般的延时阈值（ms）。取值范围为[1-1000]。默认：70。
  policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.poor_network_latency
    integer    网络差的延时阈值（ms）。取值范围为[1-1000]。默认：100。
  policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.reducing_step
    integer    降速步伐（KB）。取值范围为[1-100]。默认：20。
  policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.slow_increasing_step
    integer    慢增速步伐（KB）。取值范围为[1-100]。默认：10。
  policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.quick_increasing_step
    integer    快增速步伐（KB）。取值范围为[1-100]。默认：20。
  policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.start_speed
    integer    传输初始速度（KB/s）。取值范围为[1-10240]。默认：1024。
  policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_block_size
    integer    测速块大小（KB）。取值范围为[64-1024]。默认：64。
  policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_time_gap
    integer    测速块时间间隔（ms）。取值范围为[1000-100000]。默认：10000。
  policy_group.policies.file_and_clipboard.file_redirection.options.compression_switch_enable
    boolean    是否开启压缩开关。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.file_and_clipboard.file_redirection.options.compression_switch_options.compression_threshold
    integer    压缩阈值（Byte）。取值范围为[0-10240]。默认：512。
  policy_group.policies.file_and_clipboard.file_redirection.options.compression_switch_options.minimum_compression_rate
    integer    最小压缩率。取值范围为[0-1000]。默认：900。
  policy_group.policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_enable
    boolean    是否开启Linux支持设置文件大小。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_options.linux_file_size_supported_threshold
    integer    Linux设置文件大小阈值（Byte）。取值范围为[0-4096]。默认：100。
  policy_group.policies.file_and_clipboard.file_redirection.options.linux_root_mount_switch_enable
    boolean    是否开启Linux根目录挂载开关。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.file_and_clipboard.file_redirection.options.linux_root_dir_list
    string    Linux根目录挂载路径。默认："\home"。
  policy_group.policies.file_and_clipboard.file_redirection.options.linux_file_mount_path
    string    Linux文件系统挂载路径。默认："\media|\Volumes|\swdb\mnt|\home|\storage|\tmp|\run\media"。
  policy_group.policies.file_and_clipboard.file_redirection.options.linux_fixed_drive_file_system_format
    string    Linux固定驱动器文件系统格式。
  policy_group.policies.file_and_clipboard.file_redirection.options.linux_removable_drive_file_system_format
    string    Linux可移动驱动器文件系统格式。默认："vfat|ntfs|msdos|fuseblk|sdcardfs|exfat|fuse.fdredir"。
  policy_group.policies.file_and_clipboard.file_redirection.options.linux_cdrom_drive_file_system_format
    string    Linux光盘驱动器文件系统格式。默认："cd9660|iso9660|udf"。
  policy_group.policies.file_and_clipboard.file_redirection.options.linux_network_drive_file_system_format
    string    Linux网络驱动器文件系统格式。默认："smbfs|afpfs|cifs"。
  policy_group.policies.file_and_clipboard.file_redirection.options.path_separator
    string    路径分隔符。默认："|"。
  policy_group.policies.file_and_clipboard.file_redirection.options.fixed_drive_enable
    boolean    是否开启固定驱动器（如: 本地磁盘）。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.file_and_clipboard.file_redirection.options.removable_drive_enable
    boolean    是否开启可移除驱动器（如: U盘）。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.file_and_clipboard.file_redirection.options.cd_rom_drive_enable
    boolean    是否开启光盘驱动器。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.file_and_clipboard.file_redirection.options.network_drive_enable
    boolean    是否开启网络驱动器。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.file_and_clipboard.file_redirection.vm_send_file_client
    boolean    是否开启发送文件（虚机到客户端）。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.file_and_clipboard.file_redirection.redirection_send_file_options.read_write_speed
    integer    读写速度（Kbps）。取值范围为[0-2147483647]。默认：0。
  policy_group.policies.file_and_clipboard.fd_mobile_client_redir_enable
    boolean    移动客户端文件重定向：取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.file_and_clipboard.clipboard_redirection
    string    剪切板重定向。取值为：
    DISABLED：表示禁用。（默认）
    SERVER_TO_CLIENT_ENABLED：表示开启服务端到客户端。
    CLIENT_TO_SERVER_ENABLED：表示开启客户端到服务端。
    TWO_WAY_ENABLED：表示开启双向。
  policy_group.policies.file_and_clipboard.clipboard_redirection_options.rich_text_redirection_enable
    boolean    是否开启剪切板富文本重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.file_and_clipboard.clipboard_redirection_options.rich_text_clipboard_redirection
    string    剪切板富文本重定向。取值为：
    DISABLED：表示禁用。（默认）
    SERVER_TO_CLIENT_ENABLED：表示开启服务端到客户端。
    CLIENT_TO_SERVER_ENABLED：表示开启客户端到服务端。
    TWO_WAY_ENABLED：表示开启双向。
  policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_file_redirection_enable
    boolean    是否开启剪切板文件重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.file_and_clipboard.clipboard_redirection_options.file_clipboard_redirection
    string    剪切板文件重定向。取值为：
    DISABLED：表示禁用。（默认）
    SERVER_TO_CLIENT_ENABLED：表示开启服务端到客户端。
    CLIENT_TO_SERVER_ENABLED：表示开启客户端到服务端。
    TWO_WAY_ENABLED：表示开启双向。
  policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_cts_enable
    boolean    本地到虚拟机长度限制开关。取值为：
    false: 标识关闭。
    ture: 标识开启。
  policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_cts
    integer    本地到虚拟机长度限制。
  policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_stc_enable
    boolean    虚拟机到本地到长度限制开关。取值为：
    false: 标识关闭。
    ture: 标识开启。
  policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_stc
    integer    虚拟机到本地长度限制。
  policy_group.policies.session.sbc.sbc_automatic_disconnection
    string    连接策略：
    - DISABLED：已禁用
    - AUTO_DISCONNECT：自动断开
    - AUTO_LOCK：自动锁屏
  policy_group.policies.session.sbc.sbc_automatic_disconnection_options.disconnection_waiting_time
    integer    等待时间（分钟）。
  policy_group.policies.session.sbc.sbc_automatic_disconnection_options.sbc_auto_logout
    boolean    是否自动注销。取值为：false：表示是。true：表示否。
  policy_group.policies.session.sbc.sbc_automatic_disconnection_options.auto_logout_options.sbc_logout_waiting_time
    integer    会话断连保留时长（分钟）。
  policy_group.policies.virtual_channel.virtual_channel_control_enable
    boolean    是否开启虚拟通道策略设置。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.virtual_channel.options.custom_virtual_channel_name
    string    自定义虚拟通道注册名。
  policy_group.policies.virtual_channel.options.virtual_channel_plugin_details
    string    虚拟通道下载配置信息，需Base64加密。
  policy_group.policies.virtual_channel.options.third_party_plugin_name
    string    第三方插件名称。
  policy_group.policies.keyboard_mouse.mouse_feedback
    string    虚拟机鼠标回馈。取值为：
    SELFADAPTION：自适应鼠标回馈。
    FORCE：强制鼠标回馈。
    CLOSE：关闭鼠标回馈。
  policy_group.policies.keyboard_mouse.mouse_simulation_mode
    string    虚拟机鼠标模拟方式。取值为：
    ABSOLUTE_POSITION：绝对位置模拟。
    RELATIVE_POSITION：相对位置模拟。
  policy_group.policies.keyboard_mouse.external_cursor_feedback
    boolean    虚拟机外部光标反馈。取值为：
    false：表示关闭。
    true：表示开启。
  policy_group.policies.bandwidth.intelligent_data_transport_flag
    string    智能显示传输。取值为：DISABLE：表示关闭。ENABLE：表示开启。DIAGNOSTIC：诊断模式。
  policy_group.policies.bandwidth.total_bandwidth_control_enable
    boolean    是否开启总带宽控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.options.total_bandwidth_control_value
    integer    总带宽控制量（Kbps）。取值范围为[10000-1000000]。默认：30000。
  policy_group.policies.bandwidth.options.display_bandwidth_percentage_enable
    boolean    显示带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.options.display_bandwidth_percentage_options.display_bandwidth_percentage_value
    integer    显示带宽百分比控制量（%）。取值范围为[0-100]。默认：65。
  policy_group.policies.bandwidth.options.multimedia_bandwidth_percentage_enable
    boolean    多媒体带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.options.multimedia_bandwidth_percentage_options.multimedia_bandwidth_percentage_value
    integer    多媒体带宽百分比控制量（%）。取值范围为[0-100]。默认：50。
  policy_group.policies.bandwidth.options.usb_bandwidth_percentage_enable
    boolean    USB带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.options.usb_bandwidth_percentage_options.usb_bandwidth_percentage_value
    integer    USB带宽百分比控制量（%）。取值范围为[0-100]。默认：100。
  policy_group.policies.bandwidth.options.pcsc_bandwidth_percentage_enable
    boolean    PCSC带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.options.pcsc_bandwidth_percentage_options.pcsc_bandwidth_percentage_value
    integer    PCSC带宽百分比控制量（%）。取值范围为[0-100]。默认：5。
  policy_group.policies.bandwidth.options.twain_bandwidth_percentage_enable
    boolean    TWAIN带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.options.twain_bandwidth_percentage_options.twain_bandwidth_percentage_value
    integer    TWAIN带宽百分比控制量（%）。取值范围为[0-100]。默认：15。
  policy_group.policies.bandwidth.options.printer_bandwidth_percentage_enable
    boolean    打印机带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.options.printer_bandwidth_percentage_options.printer_bandwidth_percentage_value
    integer    打印机带宽百分比控制量（%）。取值范围为[0-100]。默认：5。
  policy_group.policies.bandwidth.options.com_bandwidth_percentage_enable
    boolean    串口带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.options.com_bandwidth_percentage_options.com_bandwidth_percentage_value
    integer    串口带宽百分比控制量（%）。取值范围为[0-100]。默认：3。
  policy_group.policies.bandwidth.options.file_redirection_bandwidth_percentage_enable
    boolean    文件重定向带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.options.file_redirection_bandwidth_percentage_options.file_redirection_bandwidth_percentage_value
    integer    文件重定向带宽百分比控制量（%）。取值范围为[0-100]。默认：30。
  policy_group.policies.bandwidth.options.clipboard_bandwidth_percentage_enable
    boolean    剪切板带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.options.clipboard_bandwidth_percentage_options.clipboard_bandwidth_percentage_value
    integer    剪切板带宽百分比控制量（%）。取值范围为[0-100]。默认：3。
  policy_group.policies.bandwidth.options.secure_channel_bandwidth_percentage_enable
    boolean    安全通道带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.options.secure_channel_bandwidth_percentage_options.secure_channel_bandwidth_percentage_value
    integer    安全通道带宽百分比控制量（%）。取值范围为[0-100]。默认：30。
  policy_group.policies.bandwidth.options.camera_bandwidth_percentage_enable
    boolean    摄像头带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.options.camera_bandwidth_percentage_options.camera_bandwidth_percentage_value
    integer    摄像头带宽百分比控制量（%）。取值范围为[0-100]。默认：30。
  policy_group.policies.bandwidth.options.virtual_channel_bandwidth_percentage_enable
    boolean    虚拟通道带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.options.virtual_channel_bandwidth_percentage_options.virtual_channel_bandwidth_percentage_value
    integer    虚拟通道带宽百分比控制量（%）。取值范围为[0-100]。默认：65。
  policy_group.policies.bandwidth.display_bandwidth_control_enable
    boolean    是否开启显示带宽控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.display_bandwidth_control_options.display_bandwidth_control_value
    integer    显示带宽控制量（Kbps）。取值范围为[500-50000]。默认：20000。
  policy_group.policies.bandwidth.multimedia_bandwidth_control_enable
    boolean    是否开启多媒体带宽控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.multimedia_bandwidth_control_options.multimedia_bandwidth_control_value
    integer    多媒体带宽控制量（Kbps）。取值范围为[5000-20000]。默认：15000。
  policy_group.policies.bandwidth.usb_bandwidth_control_enable
    boolean    是否开启USB带宽控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.usb_bandwidth_control_options.usb_bandwidth_control_value
    integer    USB带宽控制量（Kbps）。取值范围为[1000-30000]。默认：30000。
  policy_group.policies.bandwidth.pcsc_bandwidth_control_enable
    boolean    是否开启PCSC控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.pcsc_bandwidth_control_options.pcsc_bandwidth_control_value
    integer    PCSC带宽控制量（Kbps）。取值范围为[1000-5000]。默认：2000。
  policy_group.policies.bandwidth.twain_bandwidth_control_enable
    boolean    是否开启TWAIN带宽控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.twain_bandwidth_control_options.twain_bandwidth_control_value
    integer    TWAIN带宽控制量（Kbps）。取值范围为[2000-10000]。默认：5000。
  policy_group.policies.bandwidth.printer_bandwidth_control_enable
    boolean    是否开启打印机带宽控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.printer_bandwidth_control_options.printer_bandwidth_control_value
    integer    打印机带宽控制量（Kbps）。取值范围为[1000-5000]。默认：2000。
  policy_group.policies.bandwidth.com_bandwidth_control_enable
    boolean    是否开启串口带宽控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.com_bandwidth_control_options.com_bandwidth_control_value
    integer    串口带宽控制量（Kbps）。取值范围为[500-2000]。默认：1000。
  policy_group.policies.bandwidth.file_redirection_bandwidth_control_enable
    boolean    是否开启文件重定向带宽控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.file_redirection_bandwidth_control_options.file_redirection_bandwidth_control_value
    integer    文件重定向带宽控制量（Kbps）。取值范围为[500-20000]。默认：10000。
  policy_group.policies.bandwidth.clipboard_bandwidth_control_enable
    boolean    是否开启剪切板带宽控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.clipboard_bandwidth_control_options.clipboard_bandwidth_control_value
    integer    剪切板带宽控制量（Kbps）。取值范围为[100-2000]。默认：1000。
  policy_group.policies.bandwidth.secure_channel_bandwidth_control_enable
    boolean    是否开启安全通道带宽控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.secure_channel_bandwidth_control_options.secure_channel_bandwidth_control_value
    integer    安全通道带宽控制量（Kbps）。取值范围为[500-20000]。默认：10000。
  policy_group.policies.bandwidth.camera_bandwidth_control_enable
    boolean    是否开启摄像头带宽控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.camera_bandwidth_control_options.camera_bandwidth_control_value
    integer    摄像头带宽控制量（Kbps）。取值范围为[0-10000]。默认：10000。
  policy_group.policies.bandwidth.virtual_channel_bandwidth_control_enable
    boolean    是否开启虚拟通道带宽控制。取值为：false：表示关闭。true：表示开启。
  policy_group.policies.bandwidth.virtual_channel_bandwidth_control_options.virtual_channel_bandwidth_control_value
    integer    虚拟通道带宽控制量（Kbps）。取值范围为[500-20000]。默认：20000。
  policy_group.policies.custom.custom_configuration1_enable
    boolean    自定义策略配置项1：
    false: 表示关闭
    true: 表示开启
  policy_group.policies.custom.options.custom_configuration1_rule
    string    配置项1内容。
  policy_group.policies.custom.options.rail_transparent_config.select_policy
    integer    策略选值原则。
  policy_group.policies.custom.options.rail_transparent_config.transparent_list_custom
    string    配置项内容。
  policy_group.policies.cloud_storage.cloud_storage_enable
    boolean    云存储配置开关：
    false: 表示关闭
    true: 表示开启
  policy_group.policies.cloud_storage.options.cloud_storage_rule
    string    配置项内容。
  policy_group.policies.user_profile.user_profile_enable
    boolean    配置文件漫游技术配置开关：
    false: 表示关闭
    true: 表示开启
  policy_group.policies.user_profile.options.user_profile_rule
    string    配置项内容。
  policy_group.policies.user_profile.options.redir_exclude_common_folders
    string    排除常用文件夹。
  policy_group.policies.user_profile.options.redir_exclude_copy0s
    string    禁止自定义文件夹/copy base = 0,copy back = 0。
  policy_group.policies.user_profile.options.redir_exclude_copy1s
    string    禁止自定义文件夹/copy base = 0,copy back = 1。
  policy_group.policies.user_profile.options.redir_exclude_copy2s
    string    禁止自定义文件夹/copy base = 1,copy back = 0。
  policy_group.policies.user_profile.options.redir_exclude_copy3s
    string    禁止自定义文件夹/copy base = 1,copy back = 1。
  policy_group.policies.user_profile.options.redir_exclude_includes
    string    允许自定义文件夹
  policy_group.policies.url_redirection.url_redirection_enable
    boolean    配置url重定向开关：
    false: 表示关闭
    true: 表示开启
  policy_group.policies.url_redirection.options.url_include_list
    string    允许重定向url。
  policy_group.policies.url_redirection.options.url_exclude_list
    string    拒绝重定向url。
  policy_group.policies.folder_redirection.folder_redirection_status
    integer    配置文件夹重定向状态：
    0: 已禁用
    1: 已启用
    2: 未配置
  policy_group.policies.folder_redirection.options.relative_path
    string    目标文件夹位置。
  policy_group.policies.folder_redirection.options.storage_paths
    string    用户存储路径。
  policy_group.policies.folder_redirection.options.include_common_folders
    integer    文件夹选项。
  policy_group.policies.folder_redirection_v2.folder_redirection_v2_status
    integer    配置文件夹重定向状态：
    0: 关闭
    1: 已启用
  policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_status
    integer    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_redirection_type
    integer    配置文件夹重定向类型：
    0: 远程
    1: 本地
  policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_storage_path
    string    文件夹重定向(v2)用户存储路径。
  policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_relative_path
    string    目标文件夹位置。
  policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_exclusive_rights
    integer    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_move_contents
    integer    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_move_content_on_policy_removal
    integer    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_status
    integer    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_redirection_type
    integer    配置文件夹重定向类型：
    0: 远程
    1: 本地
  policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_storage_path
    string    文件夹重定向(v2)用户存储路径。
  policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_relative_path
    string    目标文件夹位置。
  policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_exclusive_rights
    integer    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_move_contents
    integer    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_move_content_on_policy_removal
    integer    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_status
    integer    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_redirection_type
    integer    配置文件夹重定向类型：
    0: 远程
    1: 本地
  policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_storage_path
    string    文件夹重定向(v2)用户存储路径。
  policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_relative_path
    string    目标文件夹位置。
  policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_exclusive_rights
    integer    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_move_contents
    integer    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_move_content_on_policy_removal
    integer    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_status
    integer    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_redirection_type
    integer    配置文件夹重定向类型：
    0: 远程
    1: 本地
  policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_storage_path
    string    文件夹重定向(v2)用户存储路径。
  policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_relative_path
    string    目标文件夹位置。
  policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_exclusive_rights
    integer    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_move_contents
    integer    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_move_content_on_policy_removal
    integer    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_status
    integer    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_redirection_type
    integer    配置文件夹重定向类型：
    0: 远程
    1: 本地
  policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_storage_path
    string    文件夹重定向(v2)用户存储路径。
  policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_relative_path
    string    目标文件夹位置。
  policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_exclusive_rights
    integer    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_move_contents
    integer    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_move_content_on_policy_removal
    integer    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.music_configurations.music_status
    integer    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  policy_group.policies.folder_redirection_v2.options.music_configurations.music_redirection_type
    integer    配置文件夹重定向类型：
    0: 远程
    1: 本地
  policy_group.policies.folder_redirection_v2.options.music_configurations.music_storage_path
    string    文件夹重定向(v2)用户存储路径。
  policy_group.policies.folder_redirection_v2.options.music_configurations.music_relative_path
    string    目标文件夹位置。
  policy_group.policies.folder_redirection_v2.options.music_configurations.music_exclusive_rights
    integer    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  policy_group.policies.folder_redirection_v2.options.music_configurations.music_move_contents
    integer    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.music_configurations.music_move_content_on_policy_removal
    integer    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_status
    integer    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_redirection_type
    integer    配置文件夹重定向类型：
    0: 远程
    1: 本地
  policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_storage_path
    string    文件夹重定向(v2)用户存储路径。
  policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_relative_path
    string    目标文件夹位置。
  policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_exclusive_rights
    integer    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_move_contents
    integer    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_move_content_on_policy_removal
    integer    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_status
    integer    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_redirection_type
    integer    配置文件夹重定向类型：
    0: 远程
    1: 本地
  policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_storage_path
    string    文件夹重定向(v2)用户存储路径。
  policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_relative_path
    string    目标文件夹位置。
  policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_exclusive_rights
    integer    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_move_contents
    integer    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_move_content_on_policy_removal
    integer    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_status
    integer    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_redirection_type
    integer    配置文件夹重定向类型：
    0: 远程
    1: 本地
  policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_storage_path
    string    文件夹重定向(v2)用户存储路径。
  policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_relative_path
    string    目标文件夹位置。
  policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_exclusive_rights
    integer    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_move_contents
    integer    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_move_content_on_policy_removal
    integer    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_status
    integer    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_redirection_type
    integer    配置文件夹重定向类型：
    0: 远程
    1: 本地
  policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_storage_path
    string    文件夹重定向(v2)用户存储路径。
  policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_relative_path
    string    目标文件夹位置。
  policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_exclusive_rights
    integer    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_move_contents
    integer    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_move_content_on_policy_removal
    integer    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.links_configurations.links_status
    integer    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  policy_group.policies.folder_redirection_v2.options.links_configurations.links_redirection_type
    integer    配置文件夹重定向类型：
    0: 远程
    1: 本地
  policy_group.policies.folder_redirection_v2.options.links_configurations.links_storage_path
    string    文件夹重定向(v2)用户存储路径。
  policy_group.policies.folder_redirection_v2.options.links_configurations.links_relative_path
    string    目标文件夹位置。
  policy_group.policies.folder_redirection_v2.options.links_configurations.links_exclusive_rights
    integer    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  policy_group.policies.folder_redirection_v2.options.links_configurations.links_move_contents
    integer    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.links_configurations.links_move_content_on_policy_removal
    integer    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_status
    integer    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_redirection_type
    integer    配置文件夹重定向类型：
    0: 远程
    1: 本地
  policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_storage_path
    string    文件夹重定向(v2)用户存储路径。
  policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_relative_path
    string    目标文件夹位置。
  policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_exclusive_rights
    integer    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_move_contents
    integer    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_move_content_on_policy_removal
    integer    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_status
    integer    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_redirection_type
    integer    配置文件夹重定向类型：
    0: 远程
    1: 本地
  policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_storage_path
    string    文件夹重定向(v2)用户存储路径。
  policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_relative_path
    string    目标文件夹位置。
  policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_exclusive_rights
    integer    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_move_contents
    integer    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_move_content_on_policy_removal
    integer    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  policy_group.policies.user_profile_management.upm_status
    integer    用户配置状态：
    0: 已禁用
    1: 已启用
    2: 未配置
  policy_group.policies.user_profile_management.options.profiles.vhd_write_back
    string    配置VHD会话回写状态：
    0: 已禁用
    1: 已启用
    2: 未配置
  policy_group.create_time
    string    策略组创建时间。
  policy_group.update_time
    string    策略组更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy_group": {
    "create_time": "2023-06-01T14:45:21.566Z",
    "description": "策略组description01271237542",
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
