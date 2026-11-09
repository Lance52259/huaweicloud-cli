# UpdatePolicyGroup

修改指定策略组的信息。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`PATCH /v1/{{project_id}}/policy-groups/{{policy_group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_group_id
    required    string    path    策略组id。
  --policy_group.policy_group_name
    required    string    body    策略组名称，名称需要满足如下规则：
    1. 由英文、数字或者下划线组成，不能有空格。
    2. 字符长度范围1-55。
  --policy_group.description
    optional    string    body    策略组描述。
  --policy_group.policies.audio.audio_redirection_enable
    optional    boolean    body    是否开启音频重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.audio.play_classification
    optional    string    body    播音场景。取值为：
    无损播音：LossLess。
    语音通话：Speech Call。
    音乐播音：Music Play。
    自动识别：Automatic Identification。
  --policy_group.policies.audio.play_redirection_enable
    optional    boolean    body    是否开启播音重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.audio.record_classification
    optional    string    body    录音场景。取值为：
    无损录音：LossLess。
    语音通话：Speech Call。
    音乐录音：Music Record。
    自动识别：Automatic Identification。
  --policy_group.policies.audio.record_redirection_enable
    optional    boolean    body    是否开启录音重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.bandwidth.camera_bandwidth_control_enable
    optional    boolean    body    是否开启摄像头带宽控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.camera_bandwidth_control_options.camera_bandwidth_control_value
    optional    integer    body    摄像头带宽控制量（Kbps）。取值范围为[0-10000]。默认：10000。
  --policy_group.policies.bandwidth.clipboard_bandwidth_control_enable
    optional    boolean    body    是否开启剪切板带宽控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.clipboard_bandwidth_control_options.clipboard_bandwidth_control_value
    optional    integer    body    剪切板带宽控制量（Kbps）。取值范围为[100-2000]。默认：1000。
  --policy_group.policies.bandwidth.com_bandwidth_control_enable
    optional    boolean    body    是否开启串口带宽控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.com_bandwidth_control_options.com_bandwidth_control_value
    optional    integer    body    串口带宽控制量（Kbps）。取值范围为[500-2000]。默认：1000。
  --policy_group.policies.bandwidth.display_bandwidth_control_enable
    optional    boolean    body    是否开启显示带宽控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.display_bandwidth_control_options.display_bandwidth_control_value
    optional    integer    body    显示带宽控制量（Kbps）。取值范围为[500-50000]。默认：20000。
  --policy_group.policies.bandwidth.file_redirection_bandwidth_control_enable
    optional    boolean    body    是否开启文件重定向带宽控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.file_redirection_bandwidth_control_options.file_redirection_bandwidth_control_value
    optional    integer    body    文件重定向带宽控制量（Kbps）。取值范围为[500-20000]。默认：10000。
  --policy_group.policies.bandwidth.intelligent_data_transport_flag
    optional    string    body    智能显示传输。取值为：DISABLE：表示关闭。ENABLE：表示开启。DIAGNOSTIC：诊断模式。
  --policy_group.policies.bandwidth.multimedia_bandwidth_control_enable
    optional    boolean    body    是否开启多媒体带宽控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.multimedia_bandwidth_control_options.multimedia_bandwidth_control_value
    optional    integer    body    多媒体带宽控制量（Kbps）。取值范围为[5000-20000]。默认：15000。
  --policy_group.policies.bandwidth.options.camera_bandwidth_percentage_enable
    optional    boolean    body    摄像头带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.options.camera_bandwidth_percentage_options.camera_bandwidth_percentage_value
    optional    integer    body    摄像头带宽百分比控制量（%）。取值范围为[0-100]。默认：30。
  --policy_group.policies.bandwidth.options.clipboard_bandwidth_percentage_enable
    optional    boolean    body    剪切板带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.options.clipboard_bandwidth_percentage_options.clipboard_bandwidth_percentage_value
    optional    integer    body    剪切板带宽百分比控制量（%）。取值范围为[0-100]。默认：3。
  --policy_group.policies.bandwidth.options.com_bandwidth_percentage_enable
    optional    boolean    body    串口带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.options.com_bandwidth_percentage_options.com_bandwidth_percentage_value
    optional    integer    body    串口带宽百分比控制量（%）。取值范围为[0-100]。默认：3。
  --policy_group.policies.bandwidth.options.display_bandwidth_percentage_enable
    optional    boolean    body    显示带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.options.display_bandwidth_percentage_options.display_bandwidth_percentage_value
    optional    integer    body    显示带宽百分比控制量（%）。取值范围为[0-100]。默认：65。
  --policy_group.policies.bandwidth.options.file_redirection_bandwidth_percentage_enable
    optional    boolean    body    文件重定向带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.options.file_redirection_bandwidth_percentage_options.file_redirection_bandwidth_percentage_value
    optional    integer    body    文件重定向带宽百分比控制量（%）。取值范围为[0-100]。默认：30。
  --policy_group.policies.bandwidth.options.multimedia_bandwidth_percentage_enable
    optional    boolean    body    多媒体带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.options.multimedia_bandwidth_percentage_options.multimedia_bandwidth_percentage_value
    optional    integer    body    多媒体带宽百分比控制量（%）。取值范围为[0-100]。默认：50。
  --policy_group.policies.bandwidth.options.pcsc_bandwidth_percentage_enable
    optional    boolean    body    PCSC带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.options.pcsc_bandwidth_percentage_options.pcsc_bandwidth_percentage_value
    optional    integer    body    PCSC带宽百分比控制量（%）。取值范围为[0-100]。默认：5。
  --policy_group.policies.bandwidth.options.printer_bandwidth_percentage_enable
    optional    boolean    body    打印机带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.options.printer_bandwidth_percentage_options.printer_bandwidth_percentage_value
    optional    integer    body    打印机带宽百分比控制量（%）。取值范围为[0-100]。默认：5。
  --policy_group.policies.bandwidth.options.secure_channel_bandwidth_percentage_enable
    optional    boolean    body    安全通道带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.options.secure_channel_bandwidth_percentage_options.secure_channel_bandwidth_percentage_value
    optional    integer    body    安全通道带宽百分比控制量（%）。取值范围为[0-100]。默认：30。
  --policy_group.policies.bandwidth.options.total_bandwidth_control_value
    optional    integer    body    总带宽控制量（Kbps）。取值范围为[10000-1000000]。默认：30000。
  --policy_group.policies.bandwidth.options.twain_bandwidth_percentage_enable
    optional    boolean    body    TWAIN带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.options.twain_bandwidth_percentage_options.twain_bandwidth_percentage_value
    optional    integer    body    TWAIN带宽百分比控制量（%）。取值范围为[0-100]。默认：15。
  --policy_group.policies.bandwidth.options.usb_bandwidth_percentage_enable
    optional    boolean    body    USB带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.options.usb_bandwidth_percentage_options.usb_bandwidth_percentage_value
    optional    integer    body    USB带宽百分比控制量（%）。取值范围为[0-100]。默认：100。
  --policy_group.policies.bandwidth.options.virtual_channel_bandwidth_percentage_enable
    optional    boolean    body    虚拟通道带宽百分比控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.options.virtual_channel_bandwidth_percentage_options.virtual_channel_bandwidth_percentage_value
    optional    integer    body    虚拟通道带宽百分比控制量（%）。取值范围为[0-100]。默认：65。
  --policy_group.policies.bandwidth.pcsc_bandwidth_control_enable
    optional    boolean    body    是否开启PCSC控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.pcsc_bandwidth_control_options.pcsc_bandwidth_control_value
    optional    integer    body    PCSC带宽控制量（Kbps）。取值范围为[1000-5000]。默认：2000。
  --policy_group.policies.bandwidth.printer_bandwidth_control_enable
    optional    boolean    body    是否开启打印机带宽控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.printer_bandwidth_control_options.printer_bandwidth_control_value
    optional    integer    body    打印机带宽控制量（Kbps）。取值范围为[1000-5000]。默认：2000。
  --policy_group.policies.bandwidth.secure_channel_bandwidth_control_enable
    optional    boolean    body    是否开启安全通道带宽控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.secure_channel_bandwidth_control_options.secure_channel_bandwidth_control_value
    optional    integer    body    安全通道带宽控制量（Kbps）。取值范围为[500-20000]。默认：10000。
  --policy_group.policies.bandwidth.total_bandwidth_control_enable
    optional    boolean    body    是否开启总带宽控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.twain_bandwidth_control_enable
    optional    boolean    body    是否开启TWAIN带宽控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.twain_bandwidth_control_options.twain_bandwidth_control_value
    optional    integer    body    TWAIN带宽控制量（Kbps）。取值范围为[2000-10000]。默认：5000。
  --policy_group.policies.bandwidth.usb_bandwidth_control_enable
    optional    boolean    body    是否开启USB带宽控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.usb_bandwidth_control_options.usb_bandwidth_control_value
    optional    integer    body    USB带宽控制量（Kbps）。取值范围为[1000-30000]。默认：30000。
  --policy_group.policies.bandwidth.virtual_channel_bandwidth_control_enable
    optional    boolean    body    是否开启虚拟通道带宽控制。取值为：false：表示关闭。true：表示开启。
  --policy_group.policies.bandwidth.virtual_channel_bandwidth_control_options.virtual_channel_bandwidth_control_value
    optional    integer    body    虚拟通道带宽控制量（Kbps）。取值范围为[500-20000]。默认：20000。
  --policy_group.policies.client.automatic_reconnection_interval
    optional    integer    body    自动重连间隔（秒）。取值范围为[1-50]。默认：5。
  --policy_group.policies.client.forbid_screen_capture
    optional    boolean    body    防截屏策略开关。
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.client.session_persistence_time
    optional    integer    body    自动重连会话保持时长（秒）。取值范围为[0-180]。默认：180。
  --policy_group.policies.cloud_storage.cloud_storage_enable
    optional    boolean    body    云存储配置开关：
    false: 表示关闭
    true: 表示开启
  --policy_group.policies.cloud_storage.options.cloud_storage_rule
    optional    string    body    配置项内容。
  --policy_group.policies.custom.custom_configuration1_enable
    optional    boolean    body    自定义策略配置项1：
    false: 表示关闭
    true: 表示开启
  --policy_group.policies.custom.options.custom_configuration1_rule
    optional    string    body    配置项1内容。
  --policy_group.policies.custom.options.rail_transparent_config.select_policy
    optional    integer    body    策略选值原则。
  --policy_group.policies.custom.options.rail_transparent_config.transparent_list_custom
    optional    string    body    配置项内容。
  --policy_group.policies.display.change_resolution_vm
    optional    boolean    body    计算机修改分辨率：取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.display.display_level
    optional    string    body    显示级别。取值为：
    LEVEL1：表示等级1。
    LEVEL2：表示等级2。
    LEVEL3：表示等级3。
    LEVEL4：表示等级4（默认/推荐）。
    LEVEL5：表示等级5。
  --policy_group.policies.display.driver_delegation_latency
    optional    integer    body    驱动托管延时（*30ms）。取值范围为[1-100]。默认：80。
  --policy_group.policies.display.driver_delegation_mode_enable
    optional    boolean    body    是否开启驱动托管模式。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.display.options.color_enhancement_enable
    optional    boolean    body    办公场景色彩增强：取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.display.options.deep_compression_options.deep_compression_level
    optional    string    body    深度压缩级别。取值为：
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
  --policy_group.policies.display.options.display_bandwidth
    optional    integer    body    带宽（Kbps）。取值范围为[256-25000]。默认：20000。
  --policy_group.policies.display.options.encoding_preset
    optional    string    body    编码预置。取值为：
    预置1：Preset 1。
    预置2：Preset 2。
    预置3：Preset 3。
    预置4：Preset 4。
    预置5：Preset 5。
    预置6：Preset 6。
    预置7：Preset 7。
  --policy_group.policies.display.options.frame_rate
    optional    integer    body    帧率（fps）。取值范围为[1-60]。默认：25。
  --policy_group.policies.display.options.gop_size
    optional    integer    body    GOP大小。取值范围为[0-65535]。默认：100。
  --policy_group.policies.display.options.lossless_compression_mode
    optional    string    body    无损压缩模式。取值为：
    Basic Compression：表示初级压缩。
    Deep Compression：表示深度压缩。
  --policy_group.policies.display.options.lossy_compression_quality
    optional    integer    body    有损压缩质量。取值范围为[20-100]。默认：85。
  --policy_group.policies.display.options.min_image_cache
    optional    integer    body    图像缓存最低容量（MB）。取值范围[0-300]，默认：200。
  --policy_group.policies.display.options.peak_video_bit_rate
    optional    integer    body    视频峰值码率（Kbps）。取值范围为[256-100000]。默认：18000。
  --policy_group.policies.display.options.quality_bandwidth_first
    optional    string    body    质量或带宽优先。取值为：
    Quality First：表示初级压缩。
    Bandwidth First：表示深度压缩。
  --policy_group.policies.display.options.smoothing_factor
    optional    integer    body    有损压缩识别阈值。取值范围为[0-255]。默认：60。
  --policy_group.policies.display.options.video_bit_rate_options.average_video_bit_rate
    optional    integer    body    视频平均码率（Kbps）。取值范围为[256-100000]。默认：18000。
  --policy_group.policies.display.options.video_frame_rate
    optional    integer    body    视频帧率（fps）。取值范围为[1-60]。默认：30。
  --policy_group.policies.display.options.video_quality_options.average_video_quality
    optional    integer    body    视频平均质量。取值范围为[5-59]。默认：15。
  --policy_group.policies.display.options.video_quality_options.highest_video_quality
    optional    integer    body    视频最高质量。取值范围为[1-59]。默认：7。
  --policy_group.policies.display.options.video_quality_options.lowest_video_quality
    optional    integer    body    视频最低质量。取值范围为[5-69]。默认：25。
  --policy_group.policies.display.rendering_acceleration_enable
    optional    boolean    body    是否开启渲染加速。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.display.rendering_acceleration_options.gpu_color_optimization_enable
    optional    boolean    body    是否开启GPU色彩优化。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.display.rendering_acceleration_options.video_acceleration_enhancement_enable
    optional    boolean    body    视频加速增强配置。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.display.rendering_acceleration_options.video_optimization_enable
    optional    boolean    body    是否开启视频场景优化。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.display.video_card_memory_size
    optional    integer    body    显卡缓存（MB）。取值范围为[0-64]。默认：64。
  --policy_group.policies.display.video_latency
    optional    integer    body    驱动托管视频延时（*30ms）。取值范围为[1-100]。默认：80。
  --policy_group.policies.file_and_clipboard.bypass_in_remote_app_enable
    optional    boolean    body    应用聚合场景下是否双向放通：取值为：
    false：表示不放通。
    true：表示放通。
  --policy_group.policies.file_and_clipboard.clipboard_redirection
    optional    string    body    剪切板重定向。取值为：
    DISABLED：表示禁用。（默认）
    SERVER_TO_CLIENT_ENABLED：表示开启服务端到客户端。
    CLIENT_TO_SERVER_ENABLED：表示开启客户端到服务端。
    TWO_WAY_ENABLED：表示开启双向。
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_file_redirection_enable
    optional    boolean    body    是否开启剪切板文件重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_cts
    optional    integer    body    本地到虚拟机长度限制。
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_cts_enable
    optional    boolean    body    本地到虚拟机长度限制开关。取值为：
    false: 标识关闭。
    ture: 标识开启。
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_stc
    optional    integer    body    虚拟机到本地长度限制。
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.clipboard_length_limit_stc_enable
    optional    boolean    body    虚拟机到本地到长度限制开关。取值为：
    false: 标识关闭。
    ture: 标识开启。
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.file_clipboard_redirection
    optional    string    body    剪切板文件重定向。取值为：
    DISABLED：表示禁用。（默认）
    SERVER_TO_CLIENT_ENABLED：表示开启服务端到客户端。
    CLIENT_TO_SERVER_ENABLED：表示开启客户端到服务端。
    TWO_WAY_ENABLED：表示开启双向。
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.rich_text_clipboard_redirection
    optional    string    body    剪切板富文本重定向。取值为：
    DISABLED：表示禁用。（默认）
    SERVER_TO_CLIENT_ENABLED：表示开启服务端到客户端。
    CLIENT_TO_SERVER_ENABLED：表示开启客户端到服务端。
    TWO_WAY_ENABLED：表示开启双向。
  --policy_group.policies.file_and_clipboard.clipboard_redirection_options.rich_text_redirection_enable
    optional    boolean    body    是否开启剪切板富文本重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.file_and_clipboard.fd_mobile_client_redir_enable
    optional    boolean    body    移动客户端文件重定向：取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.file_and_clipboard.file_redirection.options.cd_rom_drive_enable
    optional    boolean    body    是否开启光盘驱动器。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.file_and_clipboard.file_redirection.options.compression_switch_enable
    optional    boolean    body    是否开启压缩开关。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.file_and_clipboard.file_redirection.options.compression_switch_options.compression_threshold
    optional    integer    body    压缩阈值（Byte）。取值范围为[0-10240]。默认：512。
  --policy_group.policies.file_and_clipboard.file_redirection.options.compression_switch_options.minimum_compression_rate
    optional    integer    body    最小压缩率。取值范围为[0-1000]。默认：900。
  --policy_group.policies.file_and_clipboard.file_redirection.options.fixed_drive_enable
    optional    boolean    body    是否开启固定驱动器（如: 本地磁盘）。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.good_network_latency
    optional    integer    body    网络优的延时阈值（ms）。取值范围为[1-1000]。默认：30。
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.normal_network_latency
    optional    integer    body    网络一般的延时阈值（ms）。取值范围为[1-1000]。默认：70。
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.poor_network_latency
    optional    integer    body    网络差的延时阈值（ms）。取值范围为[1-1000]。默认：100。
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.quick_increasing_step
    optional    integer    body    快增速步伐（KB）。取值范围为[1-100]。默认：20。
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.reducing_step
    optional    integer    body    降速步伐（KB）。取值范围为[1-100]。默认：20。
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.slow_increasing_step
    optional    integer    body    慢增速步伐（KB）。取值范围为[1-100]。默认：10。
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.start_speed
    optional    integer    body    传输初始速度（KB/s）。取值范围为[1-10240]。默认：1024。
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_block_size
    optional    integer    body    测速块大小（KB）。取值范围为[64-1024]。默认：64。
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_time_gap
    optional    integer    body    测速块时间间隔（ms）。取值范围为[1000-100000]。默认：10000。
  --policy_group.policies.file_and_clipboard.file_redirection.options.fluid_control_switch_enable
    optional    boolean    body    是否开启流控开关。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_cdrom_drive_file_system_format
    optional    string    body    Linux光盘驱动器文件系统格式。默认："cd9660|iso9660|udf"。
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_file_mount_path
    optional    string    body    Linux文件系统挂载路径。默认："\media|\Volumes|\swdb\mnt|\home|\storage|\tmp|\run\media"。
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_enable
    optional    boolean    body    是否开启Linux支持设置文件大小。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_options.linux_file_size_supported_threshold
    optional    integer    body    Linux设置文件大小阈值（Byte）。取值范围为[0-4096]。默认：100。
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_fixed_drive_file_system_format
    optional    string    body    Linux固定驱动器文件系统格式。
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_network_drive_file_system_format
    optional    string    body    Linux网络驱动器文件系统格式。默认："smbfs|afpfs|cifs"。
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_removable_drive_file_system_format
    optional    string    body    Linux可移动驱动器文件系统格式。默认："vfat|ntfs|msdos|fuseblk|sdcardfs|exfat|fuse.fdredir"。
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_root_dir_list
    optional    string    body    Linux根目录挂载路径。默认："\home"。
  --policy_group.policies.file_and_clipboard.file_redirection.options.linux_root_mount_switch_enable
    optional    boolean    body    是否开启Linux根目录挂载开关。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.file_and_clipboard.file_redirection.options.network_drive_enable
    optional    boolean    body    是否开启网络驱动器。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.file_and_clipboard.file_redirection.options.path_separator
    optional    string    body    路径分隔符。默认："|"。
  --policy_group.policies.file_and_clipboard.file_redirection.options.removable_drive_enable
    optional    boolean    body    是否开启可移除驱动器（如: U盘）。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.file_and_clipboard.file_redirection.redirection_mode
    optional    string    body    文件重定向。取值为：
    DISABLED：表示禁用。（默认）
    READ_ONLY：表示只读。
    READ_AND_WRITE：表示读写。
  --policy_group.policies.file_and_clipboard.file_redirection.redirection_send_file_options.read_write_speed
    optional    integer    body    读写速度（Kbps）。取值范围为[0-2147483647]。默认：0。
  --policy_group.policies.file_and_clipboard.file_redirection.vm_send_file_client
    optional    boolean    body    是否开启发送文件（虚机到客户端）。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.folder_redirection.folder_redirection_status
    optional    integer    body    配置文件夹重定向状态：
    0: 已禁用
    1: 已启用
    2: 未配置
  --policy_group.policies.folder_redirection.options.include_common_folders
    optional    integer    body    文件夹选项。
  --policy_group.policies.folder_redirection.options.relative_path
    optional    string    body    目标文件夹位置。
  --policy_group.policies.folder_redirection.options.storage_paths
    optional    string    body    用户存储路径。
  --policy_group.policies.folder_redirection_v2.folder_redirection_v2_status
    optional    integer    body    配置文件夹重定向状态：
    0: 关闭
    1: 已启用
  --policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_exclusive_rights
    optional    integer    body    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  --policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_move_content_on_policy_removal
    optional    integer    body    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_move_contents
    optional    integer    body    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_redirection_type
    optional    integer    body    配置文件夹重定向类型：
    0: 远程
    1: 本地
  --policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_relative_path
    optional    string    body    目标文件夹位置。
  --policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_status
    optional    integer    body    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  --policy_group.policies.folder_redirection_v2.options.app_data_roaming_configurations.app_data_roaming_storage_path
    optional    string    body    文件夹重定向(v2)用户存储路径。
  --policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_exclusive_rights
    optional    integer    body    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  --policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_move_content_on_policy_removal
    optional    integer    body    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_move_contents
    optional    integer    body    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_redirection_type
    optional    integer    body    配置文件夹重定向类型：
    0: 远程
    1: 本地
  --policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_relative_path
    optional    string    body    目标文件夹位置。
  --policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_status
    optional    integer    body    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  --policy_group.policies.folder_redirection_v2.options.contacts_configurations.contacts_storage_path
    optional    string    body    文件夹重定向(v2)用户存储路径。
  --policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_exclusive_rights
    optional    integer    body    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  --policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_move_content_on_policy_removal
    optional    integer    body    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_move_contents
    optional    integer    body    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_redirection_type
    optional    integer    body    配置文件夹重定向类型：
    0: 远程
    1: 本地
  --policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_relative_path
    optional    string    body    目标文件夹位置。
  --policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_status
    optional    integer    body    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  --policy_group.policies.folder_redirection_v2.options.desktop_configurations.desktop_storage_path
    optional    string    body    文件夹重定向(v2)用户存储路径。
  --policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_exclusive_rights
    optional    integer    body    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  --policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_move_content_on_policy_removal
    optional    integer    body    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_move_contents
    optional    integer    body    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_redirection_type
    optional    integer    body    配置文件夹重定向类型：
    0: 远程
    1: 本地
  --policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_relative_path
    optional    string    body    目标文件夹位置。
  --policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_status
    optional    integer    body    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  --policy_group.policies.folder_redirection_v2.options.documents_configurations.documents_storage_path
    optional    string    body    文件夹重定向(v2)用户存储路径。
  --policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_exclusive_rights
    optional    integer    body    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  --policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_move_content_on_policy_removal
    optional    integer    body    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_move_contents
    optional    integer    body    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_redirection_type
    optional    integer    body    配置文件夹重定向类型：
    0: 远程
    1: 本地
  --policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_relative_path
    optional    string    body    目标文件夹位置。
  --policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_status
    optional    integer    body    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  --policy_group.policies.folder_redirection_v2.options.downloads_configurations.downloads_storage_path
    optional    string    body    文件夹重定向(v2)用户存储路径。
  --policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_exclusive_rights
    optional    integer    body    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  --policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_move_content_on_policy_removal
    optional    integer    body    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_move_contents
    optional    integer    body    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_redirection_type
    optional    integer    body    配置文件夹重定向类型：
    0: 远程
    1: 本地
  --policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_relative_path
    optional    string    body    目标文件夹位置。
  --policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_status
    optional    integer    body    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  --policy_group.policies.folder_redirection_v2.options.favorites_configurations.favorites_storage_path
    optional    string    body    文件夹重定向(v2)用户存储路径。
  --policy_group.policies.folder_redirection_v2.options.links_configurations.links_exclusive_rights
    optional    integer    body    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  --policy_group.policies.folder_redirection_v2.options.links_configurations.links_move_content_on_policy_removal
    optional    integer    body    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.links_configurations.links_move_contents
    optional    integer    body    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.links_configurations.links_redirection_type
    optional    integer    body    配置文件夹重定向类型：
    0: 远程
    1: 本地
  --policy_group.policies.folder_redirection_v2.options.links_configurations.links_relative_path
    optional    string    body    目标文件夹位置。
  --policy_group.policies.folder_redirection_v2.options.links_configurations.links_status
    optional    integer    body    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  --policy_group.policies.folder_redirection_v2.options.links_configurations.links_storage_path
    optional    string    body    文件夹重定向(v2)用户存储路径。
  --policy_group.policies.folder_redirection_v2.options.music_configurations.music_exclusive_rights
    optional    integer    body    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  --policy_group.policies.folder_redirection_v2.options.music_configurations.music_move_content_on_policy_removal
    optional    integer    body    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.music_configurations.music_move_contents
    optional    integer    body    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.music_configurations.music_redirection_type
    optional    integer    body    配置文件夹重定向类型：
    0: 远程
    1: 本地
  --policy_group.policies.folder_redirection_v2.options.music_configurations.music_relative_path
    optional    string    body    目标文件夹位置。
  --policy_group.policies.folder_redirection_v2.options.music_configurations.music_status
    optional    integer    body    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  --policy_group.policies.folder_redirection_v2.options.music_configurations.music_storage_path
    optional    string    body    文件夹重定向(v2)用户存储路径。
  --policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_exclusive_rights
    optional    integer    body    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  --policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_move_content_on_policy_removal
    optional    integer    body    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_move_contents
    optional    integer    body    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_redirection_type
    optional    integer    body    配置文件夹重定向类型：
    0: 远程
    1: 本地
  --policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_relative_path
    optional    string    body    目标文件夹位置。
  --policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_status
    optional    integer    body    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  --policy_group.policies.folder_redirection_v2.options.pictures_configurations.pictures_storage_path
    optional    string    body    文件夹重定向(v2)用户存储路径。
  --policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_exclusive_rights
    optional    integer    body    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  --policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_move_content_on_policy_removal
    optional    integer    body    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_move_contents
    optional    integer    body    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_redirection_type
    optional    integer    body    配置文件夹重定向类型：
    0: 远程
    1: 本地
  --policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_relative_path
    optional    string    body    目标文件夹位置。
  --policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_status
    optional    integer    body    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  --policy_group.policies.folder_redirection_v2.options.saved_games_configurations.saved_games_storage_path
    optional    string    body    文件夹重定向(v2)用户存储路径。
  --policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_exclusive_rights
    optional    integer    body    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  --policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_move_content_on_policy_removal
    optional    integer    body    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_move_contents
    optional    integer    body    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_redirection_type
    optional    integer    body    配置文件夹重定向类型：
    0: 远程
    1: 本地
  --policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_relative_path
    optional    string    body    目标文件夹位置。
  --policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_status
    optional    integer    body    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  --policy_group.policies.folder_redirection_v2.options.searches_configurations.searches_storage_path
    optional    string    body    文件夹重定向(v2)用户存储路径。
  --policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_exclusive_rights
    optional    integer    body    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  --policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_move_content_on_policy_removal
    optional    integer    body    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_move_contents
    optional    integer    body    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_redirection_type
    optional    integer    body    配置文件夹重定向类型：
    0: 远程
    1: 本地
  --policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_relative_path
    optional    string    body    目标文件夹位置。
  --policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_status
    optional    integer    body    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  --policy_group.policies.folder_redirection_v2.options.start_menu_configurations.start_menu_storage_path
    optional    string    body    文件夹重定向(v2)用户存储路径。
  --policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_exclusive_rights
    optional    integer    body    是否开启用户对该文件夹的独占控制权限：
    0: 禁用
    1: 开启
  --policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_move_content_on_policy_removal
    optional    integer    body    禁用或删除策略时，是否将内容移回本地用户配置文件位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_move_contents
    optional    integer    body    启用文件夹重定向策略时，是否将现有内容移动到新位置：
    0: 否
    1: 是
  --policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_redirection_type
    optional    integer    body    配置文件夹重定向类型：
    0: 远程
    1: 本地
  --policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_relative_path
    optional    string    body    目标文件夹位置。
  --policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_status
    optional    integer    body    配置文件夹重定向状态：
    0: 未选取
    1: 已选取
  --policy_group.policies.folder_redirection_v2.options.videos_configurations.videos_storage_path
    optional    string    body    文件夹重定向(v2)用户存储路径。
  --policy_group.policies.keyboard_mouse.external_cursor_feedback
    optional    boolean    body    虚拟机外部光标反馈。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.keyboard_mouse.mouse_feedback
    optional    string    body    虚拟机鼠标回馈。取值为：
    SELFADAPTION：自适应鼠标回馈。
    FORCE：强制鼠标回馈。
    CLOSE：关闭鼠标回馈。
  --policy_group.policies.keyboard_mouse.mouse_simulation_mode
    optional    string    body    虚拟机鼠标模拟方式。取值为：
    ABSOLUTE_POSITION：绝对位置模拟。
    RELATIVE_POSITION：相对位置模拟。
  --policy_group.policies.peripherals.device_redirection.camera_redirection.options.camera_compression_method
    optional    string    body    摄像头数据压缩方式。取值为：H.264。
  --policy_group.policies.peripherals.device_redirection.camera_redirection.options.camera_frame_rate
    optional    integer    body    摄像头帧率（fps）。取值范围为[1-30]。默认：15。
  --policy_group.policies.peripherals.device_redirection.camera_redirection.options.camera_max_heigth
    optional    integer    body    摄像头最大高度（pixel）。取值范围为[1-9999]。默认：3000。
  --policy_group.policies.peripherals.device_redirection.camera_redirection.options.camera_max_width
    optional    integer    body    摄像头最大宽度（pixel）。取值范围为[1-9999]。默认：3000。
  --policy_group.policies.peripherals.device_redirection.camera_redirection.video_compress_enable
    optional    boolean    body    是否开启摄像头设备重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.peripherals.device_redirection.image_compression_level
    optional    string    body    图形压缩级别。取值为：
    - 不压缩：none。
    - 低（速度最快）：low。
    - 中（速度适中）：medium。
    - 高（速度最慢）：high。
    - 无损（无损压缩）：lossless。
    - 低损（低损压缩）：low-loss。
    - 中损（中损压缩）：medium-loss。
    - 高损（高损压缩）：high-loss。
  --policy_group.policies.peripherals.device_redirection.printer_redirection.options.sync_client_default_printer_enable
    optional    boolean    body    是否开启同步客户端默认打印机。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.peripherals.device_redirection.printer_redirection.options.universal_printer_driver
    optional    string    body    通用打印机驱动。取值为：- Default：linux客户端选择Universal Printing- PS，windows客户端选择HDP XPSDrv Driver。- HDP XPSDrv Driver。- Universal Printing PCL 5。- Universal Printing PCL 6。- Universal Printing PS。
  --policy_group.policies.peripherals.device_redirection.printer_redirection.printer_enable
    optional    boolean    body    是否开启打印机设备重定向。取值为：
    - false：表示关闭。
    - true：表示开启。
  --policy_group.policies.peripherals.device_redirection.session_printer.options.session_printer_customization_policy
    optional    string    body    会话打印机自定义策略。
  --policy_group.policies.peripherals.device_redirection.session_printer.session_printer_enable
    optional    boolean    body    是否开启会话打印机。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.peripherals.device_redirection.twain_redirection_enable
    optional    boolean    body    是否开启TWAIN设备重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.peripherals.serial_port_redirection.options.auto_connect_enable
    optional    boolean    body    是否自动连接客户端串口。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.peripherals.serial_port_redirection.serial_port_enable
    optional    boolean    body    是否开启串口重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.peripherals.usb_device_common.common_options.remove_smart_card_disconnect_enable
    optional    boolean    body    是否移除智能卡断开用户会话。取值为：
    false：表示关闭。
    true：表示开启。
  --policy_group.policies.peripherals.usb_device_common.pcsc_smart_card_enable
    optional    string    body    是否开启PC/SC智能卡重定向。取值为：
    Enable：表示已启动。
    Closed：表示已关闭。
    Disable：表示已禁用。
  --policy_group.policies.peripherals.usb_port_redirection.options.network_devices_enable
    optional    boolean    body    是否开启网络设备（如：无线网卡）。取值为：
    - false：表示关闭。
    - true：表示开启。
  --policy_group.policies.peripherals.usb_port_redirection.options.other_usb_devices_enable
    optional    boolean    body    是否开启其他USB设备重定向。取值为：
    - false：表示关闭。
    - true：表示开启。
  --policy_group.policies.peripherals.usb_port_redirection.options.usb_image_enable
    optional    boolean    body    是否开启图像设备（如: 扫描仪）。取值为：
    - false：表示关闭。
    - true：表示开启。
  --policy_group.policies.peripherals.usb_port_redirection.options.usb_printer_enable
    optional    boolean    body    是否开启打印设备（如: 打印机）。取值为：
    - false：表示关闭。
    - true：表示开启。
  --policy_group.policies.peripherals.usb_port_redirection.options.usb_redirection_customization_policy
    optional    string    body    USB端口重定向自定义策略。
  --policy_group.policies.peripherals.usb_port_redirection.options.usb_redirection_mode
    optional    string    body    USB 重定向模式。取值为：
    - Classical mode：经典模式。
    - Common mode：通用模式。
  --policy_group.policies.peripherals.usb_port_redirection.options.usb_smart_card_enable
    optional    boolean    body    是否开启智能卡设备（如：Ukey）。取值为：
    - false：表示关闭。
    - true：表示开启。
  --policy_group.policies.peripherals.usb_port_redirection.options.usb_storage_enable
    optional    boolean    body    是否开启存储设备（如: U盘）。取值为：
    - false：表示关闭。
    - true：表示开启。
  --policy_group.policies.peripherals.usb_port_redirection.options.usb_video_enable
    optional    boolean    body    是否开启视频设备（如: 摄像头）。取值为：
    - false：表示关闭。
    - true：表示开启。
  --policy_group.policies.peripherals.usb_port_redirection.options.wireless_devices_enable
    optional    boolean    body    是否开启无线设备（如：蓝牙）。取值为：
    - false：表示关闭。
    - true：表示开启。
  --policy_group.policies.peripherals.usb_port_redirection.usb_enable
    optional    boolean    body    是否开启USB端口重定向。取值为：
    - false：表示关闭。
    - true：表示开启。
  --policy_group.policies.session.sbc.sbc_automatic_disconnection
    optional    string    body    连接策略：
    - DISABLED：已禁用
    - AUTO_DISCONNECT：自动断开
    - AUTO_LOCK：自动锁屏
  --policy_group.policies.session.sbc.sbc_automatic_disconnection_options.auto_logout_options.sbc_logout_waiting_time
    optional    integer    body    会话断连保留时长（分钟）。
  --policy_group.policies.session.sbc.sbc_automatic_disconnection_options.disconnection_waiting_time
    optional    integer    body    等待时间（分钟）。
  --policy_group.policies.session.sbc.sbc_automatic_disconnection_options.sbc_auto_logout
    optional    boolean    body    是否自动注销。取值为：false：表示是。true：表示否。
  --policy_group.policies.url_redirection.options.url_exclude_list
    optional    string    body    拒绝重定向url。
  --policy_group.policies.url_redirection.options.url_include_list
    optional    string    body    允许重定向url。
  --policy_group.policies.url_redirection.url_redirection_enable
    optional    boolean    body    配置url重定向开关：
    false: 表示关闭
    true: 表示开启
  --policy_group.policies.user_profile.options.redir_exclude_common_folders
    optional    string    body    排除常用文件夹。
  --policy_group.policies.user_profile.options.redir_exclude_copy0s
    optional    string    body    禁止自定义文件夹/copy base = 0,copy back = 0。
  --policy_group.policies.user_profile.options.redir_exclude_copy1s
    optional    string    body    禁止自定义文件夹/copy base = 0,copy back = 1。
  --policy_group.policies.user_profile.options.redir_exclude_copy2s
    optional    string    body    禁止自定义文件夹/copy base = 1,copy back = 0。
  --policy_group.policies.user_profile.options.redir_exclude_copy3s
    optional    string    body    禁止自定义文件夹/copy base = 1,copy back = 1。
  --policy_group.policies.user_profile.options.redir_exclude_includes
    optional    string    body    允许自定义文件夹
  --policy_group.policies.user_profile.options.user_profile_rule
    optional    string    body    配置项内容。
  --policy_group.policies.user_profile.user_profile_enable
    optional    boolean    body    配置文件漫游技术配置开关：
    false: 表示关闭
    true: 表示开启
  --policy_group.policies.user_profile_management.options.profiles.vhd_write_back
    optional    string    body    配置VHD会话回写状态：
    0: 已禁用
    1: 已启用
    2: 未配置
  --policy_group.policies.user_profile_management.upm_status
    optional    integer    body    用户配置状态：
    0: 已禁用
    1: 已启用
    2: 未配置
  --policy_group.policies.virtual_channel.options.custom_virtual_channel_name
    optional    string    body    自定义虚拟通道注册名。
  --policy_group.policies.virtual_channel.options.third_party_plugin_name
    optional    string    body    第三方插件名称。
  --policy_group.policies.virtual_channel.options.virtual_channel_plugin_details
    optional    string    body    虚拟通道下载配置信息，需Base64加密。
  --policy_group.policies.virtual_channel.virtual_channel_control_enable
    optional    boolean    body    是否开启虚拟通道策略设置。取值为：false：表示关闭。true：表示开启。
  --policy_group.priority
    optional    integer    body    优先级。
  --policy_group.targets.[N].target_id
    optional    string    body    对象ID。
  --policy_group.targets.[N].target_name
    optional    string    body    对象名称。
  --policy_group.targets.[N].target_type
    optional    string    body    对象类型。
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp UpdatePolicyGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp UpdatePolicyGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp UpdatePolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    被修改策略主键。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "2c9080c97f310b73017f3f9501070043"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
