# UpdatePoliciesOfPolicyGroup

修改一个策略组的部分或者所有策略项。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/policy-groups/{{policy_group_id}}/policies`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_group_id
    required    string    path    策略组id。
  --policies.audio.audio_redirection_enable
    optional    boolean    body    是否开启音频重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.audio.audio_transmission_mode
    optional    string    body    音频传输方式。取值为：
    可靠传输：Reliable Transmission。
    实时传输：Real Time Transmission。
  --policies.audio.play_agc
    optional    string    body    播音增益。取值为：不开启增益：Disable AGC。开启增益，最小值为4000，最大值为32000，中间取值，从10000开始间隔为1000的递增序列。如：4000、6000、8000、10000、11000、12000、13000等。
  --policies.audio.play_amplitude_threshold
    optional    string    body    播音检测振幅阈值。取值为：2048、4096、5120、6144、7168、8192。
  --policies.audio.play_classification
    optional    string    body    播音场景。取值为：
    无损播音：LossLess。
    语音通话：Speech Call。
    音乐播音：Music Play。
    自动识别：Automatic Identification。
  --policies.audio.play_crc
    optional    string    body    播音设置冗余。取值为：
    不开启冗余：Disable CRC。
    开启冗余：Enable CRC。
  --policies.audio.play_delay_threshold
    optional    string    body    播音控制时延阈值。取值为：最小值为160，最大值为2500。中间取值，400以下为40的递增序列，1000以下为50的递增序列。从高到低为：2500、2000、1800、1500、1200、1000、950、900、850等。
  --policies.audio.play_denoising
    optional    string    body    播音降噪。取值为：
    不开启降噪：Disable Denoising。
    开启降噪，最小值为-100，最大值为-5，中间取值，间隔为5的递增序列。如：-100、-95、-90、-85等。
  --policies.audio.play_device_mode
    optional    string    body    播音设置模式。取值为：
    播音设备共享模式：Play Device In Shared Mode。
    播音设备独占模式：Play Device In Exclusive Mode。
  --policies.audio.play_prefill_data
    optional    string    body    播音音乐预充数据。取值为：不预充：Do Not Prefill Data。预充取值：最小值为50，最大值为2000，250以前为50的递增序列，500以前为100的递增序列。从高到低取值如：2000、1500、1000、500、400、300、250。
  --policies.audio.play_quality
    optional    string    body    播音质量。取值为：
    低：Low。
    中：Middle。
    高：High
  --policies.audio.play_redirection_enable
    optional    boolean    body    是否开启播音重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.audio.play_volume
    optional    string    body    播音设置音量。
    不设置音量取值为：Do Not Set Volume。
    音量设置，最小值为10，最大值为100，中间取值，间隔为5的递增序列。如：10、15、20、25等。
  --policies.audio.play_volume_ratio
    optional    string    body    播音设置音量线性系数。取值为：
    不设置：Do Not Set Volume Ratio。
    低：Low。
    中：Middle。
    高：High。
  --policies.audio.record_agc
    optional    string    body    录音增益。取值为：不开启增益：Disable AGC。开启增益，最小值为4000，最大值为32000，中间取值，从10000开始间隔为1000的递增序列。如：4000、6000、8000、10000、11000、12000、13000等。
  --policies.audio.record_amplitude_threshold
    optional    string    body    录音检测振幅阈值。取值为：2048、4096、5120、6144、7168、8192。
  --policies.audio.record_classification
    optional    string    body    录音场景。取值为：
    无损录音：LossLess。
    语音通话：Speech Call。
    音乐录音：Music Record。
    自动识别：Automatic Identification。
  --policies.audio.record_crc
    optional    string    body    录音设置冗余。取值为：
    不开启冗余：Disable CRC。
    开启冗余：Enable CRC。
  --policies.audio.record_delay_threshold
    optional    string    body    录音控制时延阈值。取值为：最小值为160，最大值为2500。中间取值，400以下为40的递增序列，1000以下为50的递增序列。从高到低为：2500、2000、1800、1500、1200、1000、950、900、850等。
  --policies.audio.record_denoising
    optional    string    body    录音降噪。取值为：
    不开启降噪：Disable Denoising。
    开启降噪，最小值为-100，最大值为-5，中间取值，间隔为5的递增序列。如：-100、-95、-90、-85等。
  --policies.audio.record_device_mode
    optional    string    body    录音设置模式。取值为：
    播音设备共享模式：Record Device In Shared Mode。
    播音设备独占模式：Record Device In Exclusive Mode。
  --policies.audio.record_quality
    optional    string    body    录音质量。取值为：
    低：Low。
    中：Middle。
    高：High。
  --policies.audio.record_redirection_enable
    optional    boolean    body    是否开启录音重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.audio.record_volume
    optional    string    body    录音设置音量。
    不设置取值为：Do Not Set Volume。
    音量设置，最小值为10，最大值为100，中间取值，间隔为5的递增序列。如：10、15、20、25等。
  --policies.audio.record_volume_ratio
    optional    string    body    录音设置音量线性系数。取值为：
    不设置：Do Not Set Volume Ratio。
    低：Low。
    中：Middle。
    高：High。
  --policies.client.autoclose_monitor_after_locked
    optional    boolean    body    锁屏后自动关闭本地显示器。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.client.autoclose_monitor_options.autoclose_monitor_wait_time
    optional    integer    body    自动关闭显示器等待时间。取值范围为[10-600000]。默认：300。
  --policies.client.automatic_reconnection_interval
    optional    integer    body    自动重连间隔（秒）。取值范围为[1-50]。默认：5。
  --policies.client.client_machine_join_domain
    optional    boolean    body    终端机器加域校验开关。
    false：表示关闭。
    true：表示开启。
  --policies.client.client_type.client_type_limit
    optional    boolean    body    是否开启终端类型登录管控。
    false：表示关闭。
    true：表示开启。
  --policies.client.client_type.options.sc_type_android
    optional    boolean    body    是否勾选Android客户端。取值为：
    false：表示未勾选。
    true：表示勾选。
  --policies.client.client_type.options.sc_type_h5
    optional    boolean    body    是否勾选Web客户端。取值为：
    false：表示未勾选。
    true：表示勾选。
  --policies.client.client_type.options.sc_type_harmony_os
    optional    boolean    body    是否勾选鸿蒙客户端。取值为：
    false：表示未勾选。
    true：表示勾选。
  --policies.client.client_type.options.sc_type_ios
    optional    boolean    body    是否勾选ios客户端。取值为：
    false：表示未勾选。
    true：表示勾选。
  --policies.client.client_type.options.sc_type_linux
    optional    boolean    body    是否勾选Linux客户端。取值为：
    false：表示未勾选。
    true：表示勾选。
  --policies.client.client_type.options.sc_type_mac
    optional    boolean    body    是否勾选macOS客户端。取值为：
    false：表示未勾选。
    true：表示勾选。
  --policies.client.client_type.options.sc_type_window
    optional    boolean    body    是否勾选Windows客户端。取值为：
    false：表示未勾选。
    true：表示勾选。
  --policies.client.client_type.options.tc_type_all
    optional    boolean    body    是否勾选全部硬件终端。取值为：
    false：表示未勾选。
    true：表示勾选。
  --policies.client.forbid_screen_capture
    optional    boolean    body    防截屏策略开关。
    false：表示关闭。
    true：表示开启。
  --policies.client.session_persistence_time
    optional    integer    body    自动重连会话保持时长（秒）。取值范围为[0-180]。默认：180。
  --policies.cloud_storage.cloud_storage_enable
    optional    boolean    body    是否开启云存储。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.cloud_storage.options.cloud_storage_rule
    optional    string    body    挂盘路径。json格式，长度不能超过500000个字符。
  --policies.custom.custom_configuration1_enable
    optional    boolean    body    自定义配置启用。
  --policies.custom.options.custom_configuration1_rule
    optional    string    body    自定义配置规则。
  --policies.display.adaptive_bitrate_control_enable
    optional    boolean    body    是否开启自适应流控。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.display.adaptive_bitrate_control_options.adaptive_average_quality_decrease_limit
    optional    integer    body    自适应视频平均质量减限。取值范围为[1-50]。默认：1。
  --policies.display.adaptive_bitrate_control_options.adaptive_average_quality_increase_limit
    optional    integer    body    自适应视频平均质量增限。取值范围为[1-50]。默认：3。
  --policies.display.adaptive_bitrate_control_options.adaptive_average_quality_lower_limit
    optional    integer    body    自适应视频平均质量下限。取值范围为[5-50]。默认：15。
  --policies.display.adaptive_bitrate_control_options.adaptive_average_quality_upper_limit
    optional    integer    body    自适应视频平均质量上限。取值范围为[5-50]。默认：25。
  --policies.display.adaptive_bitrate_control_options.adaptive_bandwidth_lower_limit
    optional    integer    body    自适应带宽下限。取值范围为[100-20000]。默认：500。
  --policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_decrease_limit
    optional    integer    body    自适应有损压缩质量减限。取值范围为[1-100]。默认：10。
  --policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_increase_limit
    optional    integer    body    自适应有损压缩质量增限。取值范围为[1-100]。默认：5。
  --policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_lower_limit
    optional    integer    body    自适应有损压缩质量下限。取值范围为[1-100]。默认：60。
  --policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_upper_limit
    optional    integer    body    自适应有损压缩质量上限。取值范围为[1-100]。默认：85。
  --policies.display.adaptive_bitrate_control_options.adaptive_min_quality_decrease_limit
    optional    integer    body    自适应视频最低质量减限。取值范围为[1-50]。默认：1。
  --policies.display.adaptive_bitrate_control_options.adaptive_min_quality_increase_limit
    optional    integer    body    自适应视频最低质量增限。取值范围为[1-50]。默认：3。
  --policies.display.adaptive_bitrate_control_options.adaptive_min_quality_lower_limit
    optional    integer    body    自适应视频最低质量下限。取值范围为[5-69]。默认：25。
  --policies.display.adaptive_bitrate_control_options.adaptive_min_quality_upper_limit
    optional    integer    body    自适应视频最低质量上限。取值范围为[5-69]。默认：30。
  --policies.display.adaptive_bitrate_control_options.expected_average_network_latency
    optional    integer    body    网络平均期望延时。取值范围为[1-2000]。默认：160。
  --policies.display.adaptive_bitrate_control_options.max_add_framerate
    optional    integer    body    帧率控制参数3。取值范围为[0-120]。默认：20。
  --policies.display.adaptive_bitrate_control_options.min_add_framerate
    optional    integer    body    帧率控制参数2。取值范围为[0-120]。默认：8。
  --policies.display.adaptive_bitrate_control_options.min_dynamic_frame_rate
    optional    integer    body    最小动态帧率（fps）。取值范围为[1-60]。默认：17。
  --policies.display.adaptive_bitrate_control_options.min_dynamic_frame_rate_lv1
    optional    integer    body    最小动态帧率Lv1（fps）。取值范围为[1-60]。默认：17。
  --policies.display.adaptive_bitrate_control_options.min_dynamic_frame_rate_lv2
    optional    integer    body    最小动态帧率Lv2（fps）。取值范围为[1-60]。默认：10。
  --policies.display.adaptive_bitrate_control_options.network_latency_threshold1
    optional    integer    body    网络延时阈值1（ms）。取值范围为[1-2000]。默认：160。
  --policies.display.adaptive_bitrate_control_options.network_latency_threshold2
    optional    integer    body    网络延时阈值2（ms）。取值范围为[1-2000]。默认：300。
  --policies.display.adaptive_bitrate_control_options.peak_bandwidth_suppression_enable
    optional    boolean    body    峰值带宽抑制：取值为：
    false：表示关闭。
    true：表示开启。
  --policies.display.adaptive_bitrate_control_options.rtt_threshold
    optional    integer    body    帧率控制参数1。取值范围为[0-1000]。默认：20。
  --policies.display.adaptive_bitrate_control_options.sub_framerate
    optional    integer    body    帧率控制参数4。取值范围为[0-120]。默认：25。
  --policies.display.application_recognition
    optional    string    body    应用感知配置。长度不能超过1024个字符。
  --policies.display.change_resolution_vm
    optional    boolean    body    计算机修改分辨率：取值为：
    false：表示关闭。
    true：表示开启。
  --policies.display.configuration1_enable
    optional    boolean    body    是否开启配置项1。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.display.default_mapping_order
    optional    string    body    默认屏幕映射顺序。默认：1,2,3,4。
  --policies.display.display_level
    optional    string    body    显示级别。取值为：
    LEVEL1：表示等级1。
    LEVEL2：表示等级2。
    LEVEL3：表示等级3。
    LEVEL4：表示等级4（默认/推荐）。
    LEVEL5：表示等级5。
    LEVEL6：表示画质优先。
    LEVEL7：表示流畅优先。
    LEVEL8：表示自定义。
  --policies.display.driver_delegation_latency
    optional    integer    body    驱动托管延时（*30ms）。取值范围为[1-100]。默认：80。
  --policies.display.driver_delegation_mode_enable
    optional    boolean    body    是否开启驱动托管模式。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.display.duplicate_display_enable
    optional    boolean    body    同屏显示。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.display.duplicate_display_mode
    optional    string    body    同屏显示模式。取值为：
    One-to-One：表示仅支持单路。
    One-to-Many：表示支持多路。
  --policies.display.options.color_enhancement_enable
    optional    boolean    body    办公场景色彩增强：取值为：
    false：表示关闭。
    true：表示开启。
  --policies.display.options.deep_compression_options.deep_compression_level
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
  --policies.display.options.display_bandwidth
    optional    integer    body    带宽（Kbps）。取值范围为[256-25000]。默认：20000。
  --policies.display.options.encoding_preset
    optional    string    body    编码预置。取值为：
    预置1：Preset 1。
    预置2：Preset 2。
    预置3：Preset 3。
    预置4：Preset 4。
    预置5：Preset 5。
    预置6：Preset 6。
    预置7：Preset 7。
  --policies.display.options.frame_rate
    optional    integer    body    帧率（fps）。取值范围为[1-60]。默认：25。
  --policies.display.options.gop_size
    optional    integer    body    GOP大小。取值范围为[0-65535]。默认：100。
  --policies.display.options.lossless_compression_mode
    optional    string    body    无损压缩模式。取值为：
    Basic Compression：表示初级压缩。
    Deep Compression：表示深度压缩。
  --policies.display.options.lossy_compression_quality
    optional    integer    body    有损压缩质量。取值范围为[20-100]。默认：85。
  --policies.display.options.min_image_cache
    optional    integer    body    图像缓存最低容量（MB）。取值范围[0-300]，默认：200。
  --policies.display.options.peak_video_bit_rate
    optional    integer    body    视频峰值码率（Kbps）。取值范围为[256-100000]。默认：18000。
  --policies.display.options.quality_bandwidth_first
    optional    string    body    质量或带宽优先。取值为：
    Quality First：表示初级压缩。
    Bandwidth First：表示深度压缩。
  --policies.display.options.smoothing_factor
    optional    integer    body    有损压缩识别阈值。取值范围为[0-255]。默认：60。
  --policies.display.options.video_bit_rate_options.average_video_bit_rate
    optional    integer    body    视频平均码率（Kbps）。取值范围为[256-100000]。默认：18000。
  --policies.display.options.video_frame_rate
    optional    integer    body    视频帧率（fps）。取值范围为[1-60]。默认：30。
  --policies.display.options.video_quality_options.average_video_quality
    optional    integer    body    视频平均质量。取值范围为[5-59]。默认：15。
  --policies.display.options.video_quality_options.highest_video_quality
    optional    integer    body    视频最高质量。取值范围为[1-59]。默认：7。
  --policies.display.options.video_quality_options.lowest_video_quality
    optional    integer    body    视频最低质量。取值范围为[5-69]。默认：25。
  --policies.display.rendering_acceleration_enable
    optional    boolean    body    是否开启渲染加速。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.display.rendering_acceleration_options.cyclical_natural_images_number
    optional    integer    body    周期自然图像数目占比阈值。取值范围为[0-100]。默认：2。
  --policies.display.rendering_acceleration_options.exiting_video_area_threshold
    optional    integer    body    退出视频区域阈值。取值范围为[0-100]。默认：8。
  --policies.display.rendering_acceleration_options.frame_rate_statistical_length
    optional    integer    body    帧率统计长度。取值范围为[2-100]。默认：4。
  --policies.display.rendering_acceleration_options.gpu_color_optimization_enable
    optional    boolean    body    是否开启GPU色彩优化。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.display.rendering_acceleration_options.image_quality_threshold
    optional    integer    body    图像质量阈值。取值范围为[0-100]。默认：0。
  --policies.display.rendering_acceleration_options.min_video_length
    optional    integer    body    识别为视频的最小高。取值范围为[0-1280]。默认：191。
  --policies.display.rendering_acceleration_options.min_video_width
    optional    integer    body    识别为视频的最小宽。取值范围为[0-1280]。默认：191。
  --policies.display.rendering_acceleration_options.non_natural_image_percentage
    optional    string    body    非自然图面积占比阈值。取值范围为[0.000001-1]。默认：0.85。
  --policies.display.rendering_acceleration_options.non_natural_images_number
    optional    integer    body    非自然图数目占比阈值。取值范围为[0-100]。默认：25。
  --policies.display.rendering_acceleration_options.refresh_frequency_threshold
    optional    integer    body    刷新率阈值。取值范围为[1-100]。默认：3。
  --policies.display.rendering_acceleration_options.single_frame_natural_percentage
    optional    string    body    单帧自然图像块占比阈值。取值范围为[0.000001-1]。默认：0.3。
  --policies.display.rendering_acceleration_options.video_acceleration_enhancement_enable
    optional    boolean    body    视频加速增强配置。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.display.rendering_acceleration_options.video_optimization_enable
    optional    boolean    body    是否开启视频场景优化。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.display.rendering_acceleration_options.video_recognition_threshold
    optional    integer    body    视频识别阈值。取值范围为[0-500]。默认：10。
  --policies.display.video_card_memory_size
    optional    integer    body    显卡缓存（MB）。取值范围为[0-64]。默认：64。
  --policies.display.video_latency
    optional    integer    body    驱动托管视频延时（*30ms）。取值范围为[1-100]。默认：80。
  --policies.domain_control.default_enabled
    optional    boolean    body    默认开关
  --policies.domain_control.domain_rules
    optional    string    body    域名
  --policies.file_and_clipboard.clip_length_limit_c2s
    optional    integer    body    剪切板客户端长度。
  --policies.file_and_clipboard.clip_length_limit_flag_c2s
    optional    boolean    body    剪切板长度表示。
  --policies.file_and_clipboard.clip_length_limit_flag_s2c
    optional    boolean    body    剪切板长度表示。
  --policies.file_and_clipboard.clip_length_limit_s2c
    optional    integer    body    剪切板客户端长度。
  --policies.file_and_clipboard.clipboard_redirection
    optional    string    body    剪切板重定向。取值为：
    DISABLED：表示禁用。（默认）
    SERVER_TO_CLIENT_ENABLED：表示开启服务端到客户端。
    CLIENT_TO_SERVER_ENABLED：表示开启客户端到服务端。
    TWO_WAY_ENABLED：表示开启双向。
  --policies.file_and_clipboard.clipboard_redirection_options.clipboard_file_redirection_enable
    optional    boolean    body    是否开启剪切板文件重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.file_and_clipboard.clipboard_redirection_options.rich_text_redirection_enable
    optional    boolean    body    是否开启剪切板富文本重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.file_and_clipboard.fd_mobile_client_redir_enable
    optional    boolean    body    移动客户端文件重定向：取值为：
    false：表示关闭。
    true：表示开启。
  --policies.file_and_clipboard.file_redirection.options.cd_rom_drive_enable
    optional    boolean    body    是否开启光盘驱动器。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.file_and_clipboard.file_redirection.options.compression_switch_enable
    optional    boolean    body    是否开启压缩开关。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.file_and_clipboard.file_redirection.options.compression_switch_options.compression_threshold
    optional    integer    body    压缩阈值（Byte）。取值范围为[0-10240]。默认：512。
  --policies.file_and_clipboard.file_redirection.options.compression_switch_options.minimum_compression_rate
    optional    integer    body    最小压缩率。取值范围为[0-1000]。默认：900。
  --policies.file_and_clipboard.file_redirection.options.fixed_drive_enable
    optional    boolean    body    是否开启固定驱动器（如: 本地磁盘）。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.good_network_latency
    optional    integer    body    网络优的延时阈值（ms）。取值范围为[1-1000]。默认：30。
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.normal_network_latency
    optional    integer    body    网络一般的延时阈值（ms）。取值范围为[1-1000]。默认：70。
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.poor_network_latency
    optional    integer    body    网络差的延时阈值（ms）。取值范围为[1-1000]。默认：100。
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.quick_increasing_step
    optional    integer    body    快增速步伐（KB）。取值范围为[1-100]。默认：20。
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.reducing_step
    optional    integer    body    降速步伐（KB）。取值范围为[1-100]。默认：20。
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.slow_increasing_step
    optional    integer    body    慢增速步伐（KB）。取值范围为[1-100]。默认：10。
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.start_speed
    optional    integer    body    传输初始速度（KB/s）。取值范围为[1-10240]。默认：1024。
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_block_size
    optional    integer    body    测速块大小（KB）。取值范围为[64-1024]。默认：64。
  --policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_time_gap
    optional    integer    body    测速块时间间隔（ms）。取值范围为[1000-100000]。默认：10000。
  --policies.file_and_clipboard.file_redirection.options.fluid_control_switch_enable
    optional    boolean    body    是否开启流控开关。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.file_and_clipboard.file_redirection.options.linux_cdrom_drive_file_system_format
    optional    string    body    Linux光盘驱动器文件系统格式。默认："cd9660|iso9660|udf"。
  --policies.file_and_clipboard.file_redirection.options.linux_file_mount_path
    optional    string    body    Linux文件系统挂载路径。默认："\media|\Volumes|\swdb\mnt|\home|\storage|\tmp|\run\media"。
  --policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_enable
    optional    boolean    body    是否开启Linux支持设置文件大小。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_options.linux_file_size_supported_threshold
    optional    integer    body    Linux设置文件大小阈值（Byte）。取值范围为[0-4096]。默认：100。
  --policies.file_and_clipboard.file_redirection.options.linux_fixed_drive_file_system_format
    optional    string    body    Linux固定驱动器文件系统格式。
  --policies.file_and_clipboard.file_redirection.options.linux_network_drive_file_system_format
    optional    string    body    Linux网络驱动器文件系统格式。默认："smbfs|afpfs|cifs"。
  --policies.file_and_clipboard.file_redirection.options.linux_removable_drive_file_system_format
    optional    string    body    Linux可移动驱动器文件系统格式。默认："vfat|ntfs|msdos|fuseblk|sdcardfs|exfat|fuse.fdredir|lifs"。
  --policies.file_and_clipboard.file_redirection.options.linux_root_dir_list
    optional    string    body    Linux根目录挂载路径。默认："\var\log"。
  --policies.file_and_clipboard.file_redirection.options.linux_root_mount_switch_enable
    optional    boolean    body    是否开启Linux根目录挂载开关。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.file_and_clipboard.file_redirection.options.network_drive_enable
    optional    boolean    body    是否开启网络驱动器。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.file_and_clipboard.file_redirection.options.path_separator
    optional    string    body    路径分隔符。默认："|"。
  --policies.file_and_clipboard.file_redirection.options.removable_drive_enable
    optional    boolean    body    是否开启可移除驱动器（如: U盘）。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.file_and_clipboard.file_redirection.redirection_mode
    optional    string    body    文件重定向。取值为：
    DISABLED：表示禁用。（默认）
    READ_ONLY：表示只读。
    READ_AND_WRITE：表示读写。
  --policies.file_and_clipboard.file_redirection.redirection_send_file_options.read_write_speed
    optional    integer    body    读写速度（Kbps）。取值范围为[0-2147483647]。默认：0。
  --policies.file_and_clipboard.file_redirection.vm_send_file_client
    optional    boolean    body    是否开启发送文件（虚机到客户端）。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.keyboard_mouse.client_mouse_send_interval
    optional    integer    body    客户端鼠标发送间隔。取值范围为[1-30]。默认：30。
  --policies.keyboard_mouse.external_cursor_feedback
    optional    boolean    body    虚拟机外部光标反馈。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.keyboard_mouse.joy_stick_flag
    optional    boolean    body    游戏操纵杆。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.keyboard_mouse.linux_client_keyboard_mode
    optional    string    body    Linux客户端键盘模式。取值为：
    EVENT：Linux客户端键盘事件模式。（默认）
    GRAPH：Linux客户端键盘图形模式。
  --policies.keyboard_mouse.linux_client_mouse_mode
    optional    string    body    Linux客户端鼠标模式。取值为：
    EVENT：Linux客户端鼠标事件模式。（默认）
    GRAPH：Linux客户端鼠标窗口模式。
  --policies.keyboard_mouse.mouse_feedback
    optional    string    body    虚拟机鼠标回馈。取值为：
    SELFADAPTION：自适应鼠标回馈。
    FORCE：强制鼠标回馈。
    CLOSE：关闭鼠标回馈。
  --policies.keyboard_mouse.mouse_simulation_mode
    optional    string    body    虚拟机鼠标模拟方式。取值为：
    ABSOLUTE_POSITION：绝对位置模拟。
    RELATIVE_POSITION：相对位置模拟。
  --policies.keyboard_mouse.selfhelp_console_enable
    optional    boolean    body    自助维护台抢占登录。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.keyboard_mouse.special_keyboard
    optional    boolean    body    特殊键盘。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.keyboard_mouse.windows_client_keyboard_mode
    optional    string    body    Windows客户端键盘模式。取值为：
    GLOBAL：Windows客户端键盘全局模式。（默认）
    WINDOW：Windows客户端键盘窗口模式。
  --policies.keyboard_mouse.windows_client_mouse_mode
    optional    string    body    Windows客户端鼠标模式。取值为：
    GLOBAL：Windows客户端鼠标全局模式。
    WINDOW：Windows客户端鼠标窗口模式。（默认）
  --policies.peripherals.device_redirection.camera_redirection.options.camera_compression_method
    optional    string    body    摄像头数据压缩方式。取值为：H.264。
  --policies.peripherals.device_redirection.camera_redirection.options.camera_frame_rate
    optional    integer    body    摄像头帧率（fps）。取值范围为[1-30]。默认：15。
  --policies.peripherals.device_redirection.camera_redirection.options.camera_max_heigth
    optional    integer    body    摄像头最大高度（pixel）。取值范围为[1-9999]。默认：3000。
  --policies.peripherals.device_redirection.camera_redirection.options.camera_max_width
    optional    integer    body    摄像头最大宽度（pixel）。取值范围为[1-9999]。默认：3000。
  --policies.peripherals.device_redirection.camera_redirection.video_compress_enable
    optional    boolean    body    是否开启摄像头设备重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.device_redirection.hid_redirection.hid_redirection_enable
    optional    boolean    body    是否开启HID（人体学设备）重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.device_redirection.hid_redirection.options.hid_redirection_customization_policy
    optional    string    body    HID重定向自定义策略。
  --policies.peripherals.device_redirection.image_compression_level
    optional    string    body    图形压缩级别。取值为：
    不压缩：none。
    低（速度最快）：low。
    中（速度适中）：medium。
    高（速度最慢）：high。
    无损（无损压缩）：lossless。
    低损（低损压缩）：low-loss。
    中损（中损压缩）：medium-loss。
    高损（高损压缩）：high-loss。
  --policies.peripherals.device_redirection.printer_redirection.options.mobile_printer_enable
    optional    boolean    body    移动客户端打印机重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.device_redirection.printer_redirection.options.network_redirect_printer_enable
    optional    boolean    body    是否开启使用端侧网络连接网络打印机开关。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.device_redirection.printer_redirection.options.print_data_compression_mode
    optional    boolean    body    是否开启打印数据压缩模式。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.device_redirection.printer_redirection.options.sync_client_default_printer_enable
    optional    boolean    body    是否开启同步客户端默认打印机。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.device_redirection.printer_redirection.options.universal_printer_driver
    optional    string    body    通用打印机驱动。取值为：Default：linux客户端选择Universal Printing PS，windows客户端选择HDP XPSDrv Driver。HDP XPSDrv Driver。Universal Printing PCL 5。Universal Printing PCL 6。Universal Printing PS。
  --policies.peripherals.device_redirection.printer_redirection.printer_enable
    optional    boolean    body    是否开启打印机设备重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.device_redirection.session_printer.options.session_printer_customization_policy
    optional    string    body    会话打印机自定义策略。长度不能超过1000个字符。
  --policies.peripherals.device_redirection.session_printer.session_printer_enable
    optional    boolean    body    是否开启会话打印机。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.device_redirection.twain_redirection_enable
    optional    boolean    body    是否开启TWAIN设备重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.driver_interface_redirection.api_redir_driver_list
    optional    string    body    自定义驱动列表。（填写安装在终端的驱动文件名或驱动文件的全路径，支持配置多个，多个之间以";"隔开），长度不能超过1000个字符。
  --policies.peripherals.parallel_port_redirection.parallel_port_enable
    optional    boolean    body    是否开启并口重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.serial_port_redirection.options.auto_connect_enable
    optional    boolean    body    是否自动连接客户端串口。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.serial_port_redirection.serial_port_enable
    optional    boolean    body    是否开启串口重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.usb_custom_policy_debug
    optional    string    body    设备调试策略。
  --policies.peripherals.usb_device_common.common_options.remove_smart_card_disconnect_enable
    optional    boolean    body    是否移除智能卡断开用户会话。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.usb_device_common.pcsc_smart_card_enable
    optional    string    body    是否开启PC/SC智能卡重定向。取值为：
    Enable：表示已启动。
    Closed：表示已关闭。
    Disable：表示已禁用。
  --policies.peripherals.usb_port_redirection.options.network_devices_enable
    optional    boolean    body    是否开启网路设备（如：无线网卡）。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.usb_port_redirection.options.other_usb_devices_enable
    optional    boolean    body    是否开启其他USB设备重定向。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.usb_port_redirection.options.usb_image_enable
    optional    boolean    body    是否开启图像设备（如: 扫描仪）。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.usb_port_redirection.options.usb_printer_enable
    optional    boolean    body    是否开启打印设备（如: 打印机）。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.usb_port_redirection.options.usb_redirection_customization_policy
    optional    string    body    USB端口重定向自定义策略，长度不能超过18000个字符。
  --policies.peripherals.usb_port_redirection.options.usb_redirection_mode
    optional    string    body    USB 重定向模式。取值为：
    经典模式：Classical mode。
    通用模式：Common mode。
  --policies.peripherals.usb_port_redirection.options.usb_smart_card_enable
    optional    boolean    body    是否开启智能卡设备（如：Ukey）。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.usb_port_redirection.options.usb_storage_enable
    optional    boolean    body    是否开启存储设备（如: U盘）。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.usb_port_redirection.options.usb_video_enable
    optional    boolean    body    是否开启视频设备（如: 摄像头）。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.usb_port_redirection.options.wireless_devices_enable
    optional    boolean    body    是否开启无线设备（如：蓝牙）。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.peripherals.usb_port_redirection.usb_enable
    optional    boolean    body    是否开启USB端口重定向。
    false：表示关闭。
    true：表示开启。
  --policies.personalized_data_mgmt.logoff_delete_user_configuration
    optional    boolean    body    启用用户文件夹重定向。
  --policies.personalized_data_mgmt.network_drive_mapping_enable
    optional    boolean    body    启用用户文件夹重定向。
  --policies.personalized_data_mgmt.network_drive_mapping_options.drive_letter
    optional    string    body    排除文件夹路径。
  --policies.personalized_data_mgmt.network_drive_mapping_options.network_drive_mapping_path
    optional    string    body    网络驱动器映射路径。
  --policies.personalized_data_mgmt.personalized_data_mgmt_path
    optional    string    body    个性化数据管理路径。
  --policies.personalized_data_mgmt.user_data_roaming_enable
    optional    boolean    body    用户数据漫游。
  --policies.personalized_data_mgmt.user_data_roaming_options.exclude_folders_path
    optional    string    body    排除文件夹路径。
  --policies.personalized_data_mgmt.user_data_roaming_options.profile_streaming_enable
    optional    boolean    body    配置文件流式处理启用。
  --policies.personalized_data_mgmt.user_data_roaming_options.roamed_files_local_path
    optional    string    body    漫游文件本地路径。
  --policies.personalized_data_mgmt.user_data_roaming_options.roaming_registry_method
    optional    string    body    排除文件夹路径。
  --policies.personalized_data_mgmt.user_data_roaming_options.roaming_registry_path
    optional    string    body    漫游注册路径。
  --policies.personalized_data_mgmt.user_folder_redirection_enable
    optional    boolean    body    启用用户文件夹重定向。
  --policies.personalized_data_mgmt.user_folder_redirection_options.appData_roaming_enale
    optional    boolean    body    应用数据漫游启用。
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_contacts
    optional    boolean    body    录音。
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_desktop
    optional    boolean    body    桌面重定向。
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_documents
    optional    boolean    body    文档。
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_downloads
    optional    boolean    body    下载。
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_favorites
    optional    boolean    body    最爱。
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_links
    optional    boolean    body    链接。
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_music
    optional    boolean    body    音乐。
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_pictures
    optional    boolean    body    照片。
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_saved_games
    optional    boolean    body    游戏存储。
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_searches
    optional    boolean    body    查找。
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_start_menu
    optional    boolean    body    开始菜单。
  --policies.personalized_data_mgmt.user_folder_redirection_options.redirec_videos
    optional    boolean    body    录音。
  --policies.personalized_data_mgmt.user_folder_redirection_options.restore_local_directories_enable
    optional    boolean    body    还原本地目录启用。
  --policies.record_audit.enable
    optional    boolean    body    是否开启录屏审计。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.record_audit.obs_bucket_name
    optional    string    body    obs 桶名。
  --policies.record_audit.obs_bucket_source
    optional    string    body    OBS桶来源。取值为：
    AUTO_CREATE：自动创建。
    CREATED：已创建的。
  --policies.record_audit.reminder_frequency
    optional    integer    body    登录时，录屏审计提醒频率（天/次）。取值为1~30天，0 表示每次登录都提醒。
  --policies.record_audit.retention_duration
    optional    integer    body    录屏文件保留时长（天）。取值为1~180天，0 表示永久保留。
  --policies.record_audit.rules.rule.app_black_list
    optional    string    body    APP开启/关闭黑名单，忽略黑名单里面的应用列表。
  --policies.record_audit.rules.rule.app_filter_type
    optional    string    body    应用过滤类型，black（黑名单）或者white（白名单）二选一。
  --policies.record_audit.rules.rule.app_white_list
    optional    string    body    APP开启/关闭白名单，仅监控配置的白名单应用列表。
  --policies.record_audit.rules.rule.audio_record
    optional    boolean    body    是否开启音频录制开关。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.record_audit.rules.rule.duration
    optional    string    body    录制视频单文件时长（分钟）。取值为：10/20/30/60。
  --policies.record_audit.rules.rule.event_enable
    optional    boolean    body    是否启动关键事件审计。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.record_audit.rules.rule.file_suffix
    optional    string    body    文件后缀，多个用"|"分隔。
  --policies.record_audit.rules.rule.fps
    optional    string    body    录制帧率。取值为：2/5/10/15。
  --policies.record_audit.rules.rule.interval_record_end_time
    optional    string    body    间隔录制结束时间，仅录制类型为interval时有效格式 "hh:mm"。
  --policies.record_audit.rules.rule.interval_record_start_time
    optional    string    body    间隔录制开始时间，仅录制类型为interval时有效 "hh:mm"。
  --policies.record_audit.rules.rule.op_type
    optional    string    body    操作触发类型，仅录制类型为userOperations时有效。取值为：
    input：表示用户输入内容即启动录屏。
    filecopy：表示用户拷贝文件即启动录屏。
  --policies.record_audit.rules.rule.record_type
    optional    string    body    录制类型。取值为：
    whole：表示全程录屏。
    interval：表示间隔录屏。
    userOperations：表示用户操作录屏。
    sessionMonitoring：监听会话生命周期录屏。
  --policies.record_audit.rules.rule.regit_paths
    optional    string    body    注册表路径，多个用"|"分隔。
  --policies.record_audit.rules.rule.resolution
    optional    string    body    分辨率设置。取值为：720P/1080P/original。
  --policies.record_audit.storage_type
    optional    string    body    存储类型。取值为：
    OBS：OBS桶类型。
    SFTP：SFTP对接类型。
  --policies.seamless.options.seamless_apply_path
    optional    string    body    软件路径。长度不能超过1000个字符。
  --policies.seamless.seamless_enable
    optional    boolean    body    是否开启通用音视频开关。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.session.auto_lock_end_time
    optional    string    body    锁定生效时间，格式 hh:mm:ss。
  --policies.session.auto_lock_start_time
    optional    string    body    锁定生效开始时间，格式 hh:mm:ss。
  --policies.session.disconnect_on_lock_flag
    optional    boolean    body    是否锁屏后断开。
  --policies.session.is_lock_screen_on_disconnect
    optional    boolean    body    是否断连锁屏。
  --policies.session.self_help_console
    optional    boolean    body    是否开启自助维护台抢占登录。取值为：false：表示关闭。true：表示开启。
  --policies.session.vdi.auto_lock_enable
    optional    boolean    body    是否开启自动锁屏。取值为：false：表示关闭。true：表示开启。
  --policies.session.vdi.auto_lock_options.auto_disconnect
    optional    string    body    自动断开或注销。取值为：AUTO_DISCONNECT：自动断开。AUTO_LOGOUT：自动注销。DISABLED：已禁用。（默认）AUTO_RESTART：自动重启。AUTO_STOP：自动停止。HIBERNATE:休眠。
  --policies.session.vdi.auto_lock_options.auto_lock_minutes
    optional    integer    body    锁屏等待时间（分钟）。取值范围为[3-86400]。默认：10。
  --policies.session.vdi.auto_lock_options.options.auto_disconnect_minutes
    optional    integer    body    断开或注销等待时间（分钟）。取值范围为[1-86400]。默认：1440。
  --policies.session.vdi.disconnect_hibernate_enable
    optional    boolean    body    是否开启断开后自动注销。取值为：0：表示关闭。1：表示开启。
  --policies.session.vdi.disconnect_hibernate_options.disconnect_hibernate_minutes
    optional    integer    body    断连休眠时间。
  --policies.session.vdi.disconnect_logout_enable
    optional    integer    body    是否开启断开后自动注销。取值为：0：表示关闭。1：表示开启。
  --policies.session.vdi.disconnect_logout_options.disconnect_logout_minutes
    optional    integer    body    断开后自动注销等待时间（分钟）。取值范围为[3-86400]。默认：10。
  --policies.session.vdi.ignore_power_status
    optional    boolean    body    强制电源管理。
  --policies.session.vdi.no_operation_hibernate_enable
    optional    boolean    body    是否开启断开后自动注销。取值为：0：表示关闭。1：表示开启。
  --policies.session.vdi.no_operation_hibernate_options.no_operation_hibernate_minutes
    optional    integer    body    策略组ID。
  --policies.user_profile.options.redir_exclude_common_folders
    optional    string    body    排除常用文件夹。json格式
  --policies.user_profile.options.redir_exclude_copy0s
    optional    string    body    禁止自定义文件夹/copy base = 0,copy back = 0。json格式
  --policies.user_profile.options.redir_exclude_copy1s
    optional    string    body    禁止自定义文件夹/copy base = 0,copy back = 1。json格式
  --policies.user_profile.options.redir_exclude_copy2s
    optional    string    body    禁止自定义文件夹/copy base = 1,copy back = 0。json格式
  --policies.user_profile.options.redir_exclude_copy3s
    optional    string    body    禁止自定义文件夹/copy base = 1,copy back = 1。json格式
  --policies.user_profile.options.redir_exclude_includes
    optional    string    body    允许自定义文件夹 json格式
  --policies.user_profile.options.user_profile_rule
    optional    string    body    配置项内容。json格式
  --policies.user_profile.user_profile_enable
    optional    boolean    body    是否开启UPM配置。取值为：
    false：表示关闭。
    true：表示开启。
  --policies.virtual_channel.options.custom_virtual_channel_name
    optional    string    body    自定义虚拟通道注册名。目前仅支持ASCII码字符，长度不能超过65535个字符。
  --policies.virtual_channel.options.third_party_plugin_name
    optional    string    body    第三方插件名称，长度不能超过65535个字符。
  --policies.virtual_channel.options.virtual_channel_plugin_details
    optional    string    body    虚拟通道下载配置信息，需Base64加密。加密前目前仅支持ASCII码字符，长度不能超过65535个字符。
  --policies.virtual_channel.virtual_channel_control_enable
    optional    boolean    body    是否开启虚拟通道策略设置。取值为：false：表示关闭。true：表示开启。
  --policies.watermark.options.color
    optional    string    body    颜色。格式：RRGGBB。默认：2a2a2a。
  --policies.watermark.options.content_color
    optional    string    body    内容颜色。
  --policies.watermark.options.content_customized
    optional    string    body    自定义内容。内容不得带有类似'>'的特殊字符。
  --policies.watermark.options.content_item_count
    optional    integer    body    条目数量。取值范围为[1-30]。默认：1。
  --policies.watermark.options.display_format
    optional    string    body    水印内容显示格式。
  --policies.watermark.options.font_size
    optional    integer    body    字体大小。取值范围为[1-200]。默认：30。
  --policies.watermark.options.lean
    optional    integer    body    倾斜度。取值范围为[-90-90]。默认：-45。
  --policies.watermark.options.opacity_setting
    optional    string    body    不透明度（%）。取值范围为[0-100]。默认："12.5"。
  --policies.watermark.options.show_style
    optional    string    body    展示方式。取值为：FIXED：固定位置。RANDOM：随机运动。
  --policies.watermark.options.user_extend_info
    optional    string    body    用户扩展信息。
  --policies.watermark.options.user_extend_info_switch
    optional    boolean    body    用户扩展信息开关。false：表示关闭。true：表示开启。
  --policies.watermark.options.watermark_security_access
    optional    boolean    body    安全优先开关。
  --policies.watermark.watermark_enable
    optional    boolean    body    是否开启水印策略设置。取值为：false：表示关闭。true：表示开启。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdatePoliciesOfPolicyGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdatePoliciesOfPolicyGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdatePoliciesOfPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policies.peripherals.usb_custom_policy_debug
    string    设备调试策略。
  policies.peripherals.usb_port_redirection.usb_enable
    boolean    是否开启USB端口重定向。
    false：表示关闭。
    true：表示开启。
  policies.peripherals.usb_port_redirection.options.usb_image_enable
    boolean    是否开启图像设备（如: 扫描仪）。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.usb_port_redirection.options.usb_video_enable
    boolean    是否开启视频设备（如: 摄像头）。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.usb_port_redirection.options.usb_printer_enable
    boolean    是否开启打印设备（如: 打印机）。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.usb_port_redirection.options.usb_storage_enable
    boolean    是否开启存储设备（如: U盘）。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.usb_port_redirection.options.wireless_devices_enable
    boolean    是否开启无线设备（如：蓝牙）。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.usb_port_redirection.options.network_devices_enable
    boolean    是否开启网路设备（如：无线网卡）。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.usb_port_redirection.options.usb_smart_card_enable
    boolean    是否开启智能卡设备（如：Ukey）。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.usb_port_redirection.options.other_usb_devices_enable
    boolean    是否开启其他USB设备重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.usb_port_redirection.options.usb_redirection_customization_policy
    string    USB端口重定向自定义策略，长度不能超过18000个字符。
  policies.peripherals.usb_port_redirection.options.usb_redirection_mode
    string    USB 重定向模式。取值为：
    经典模式：Classical mode。
    通用模式：Common mode。
  policies.peripherals.device_redirection.printer_redirection.printer_enable
    boolean    是否开启打印机设备重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.device_redirection.printer_redirection.options.mobile_printer_enable
    boolean    移动客户端打印机重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.device_redirection.printer_redirection.options.print_data_compression_mode
    boolean    是否开启打印数据压缩模式。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.device_redirection.printer_redirection.options.sync_client_default_printer_enable
    boolean    是否开启同步客户端默认打印机。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.device_redirection.printer_redirection.options.universal_printer_driver
    string    通用打印机驱动。取值为：Default：linux客户端选择Universal Printing PS，windows客户端选择HDP XPSDrv Driver。HDP XPSDrv Driver。Universal Printing PCL 5。Universal Printing PCL 6。Universal Printing PS。
  policies.peripherals.device_redirection.printer_redirection.options.network_redirect_printer_enable
    boolean    是否开启使用端侧网络连接网络打印机开关。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.device_redirection.session_printer.session_printer_enable
    boolean    是否开启会话打印机。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.device_redirection.session_printer.options.session_printer_customization_policy
    string    会话打印机自定义策略。长度不能超过1000个字符。
  policies.peripherals.device_redirection.camera_redirection.video_compress_enable
    boolean    是否开启摄像头设备重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.device_redirection.camera_redirection.options.camera_frame_rate
    integer    摄像头帧率（fps）。取值范围为[1-30]。默认：15。
  policies.peripherals.device_redirection.camera_redirection.options.camera_max_width
    integer    摄像头最大宽度（pixel）。取值范围为[1-9999]。默认：3000。
  policies.peripherals.device_redirection.camera_redirection.options.camera_max_heigth
    integer    摄像头最大高度（pixel）。取值范围为[1-9999]。默认：3000。
  policies.peripherals.device_redirection.camera_redirection.options.camera_compression_method
    string    摄像头数据压缩方式。取值为：H.264。
  policies.peripherals.device_redirection.twain_redirection_enable
    boolean    是否开启TWAIN设备重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.device_redirection.image_compression_level
    string    图形压缩级别。取值为：
    不压缩：none。
    低（速度最快）：low。
    中（速度适中）：medium。
    高（速度最慢）：high。
    无损（无损压缩）：lossless。
    低损（低损压缩）：low-loss。
    中损（中损压缩）：medium-loss。
    高损（高损压缩）：high-loss。
  policies.peripherals.device_redirection.hid_redirection.hid_redirection_enable
    boolean    是否开启HID（人体学设备）重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.device_redirection.hid_redirection.options.hid_redirection_customization_policy
    string    HID重定向自定义策略。
  policies.peripherals.usb_device_common.pcsc_smart_card_enable
    string    是否开启PC/SC智能卡重定向。取值为：
    Enable：表示已启动。
    Closed：表示已关闭。
    Disable：表示已禁用。
  policies.peripherals.usb_device_common.common_options.remove_smart_card_disconnect_enable
    boolean    是否移除智能卡断开用户会话。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.serial_port_redirection.serial_port_enable
    boolean    是否开启串口重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.serial_port_redirection.options.auto_connect_enable
    boolean    是否自动连接客户端串口。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.parallel_port_redirection.parallel_port_enable
    boolean    是否开启并口重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policies.peripherals.driver_interface_redirection.api_redir_driver_list
    string    自定义驱动列表。（填写安装在终端的驱动文件名或驱动文件的全路径，支持配置多个，多个之间以";"隔开），长度不能超过1000个字符。
  policies.audio.audio_redirection_enable
    boolean    是否开启音频重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policies.audio.play_volume
    string    播音设置音量。
    不设置音量取值为：Do Not Set Volume。
    音量设置，最小值为10，最大值为100，中间取值，间隔为5的递增序列。如：10、15、20、25等。
  policies.audio.play_volume_ratio
    string    播音设置音量线性系数。取值为：
    不设置：Do Not Set Volume Ratio。
    低：Low。
    中：Middle。
    高：High。
  policies.audio.record_volume
    string    录音设置音量。
    不设置取值为：Do Not Set Volume。
    音量设置，最小值为10，最大值为100，中间取值，间隔为5的递增序列。如：10、15、20、25等。
  policies.audio.record_volume_ratio
    string    录音设置音量线性系数。取值为：
    不设置：Do Not Set Volume Ratio。
    低：Low。
    中：Middle。
    高：High。
  policies.audio.audio_transmission_mode
    string    音频传输方式。取值为：
    可靠传输：Reliable Transmission。
    实时传输：Real Time Transmission。
  policies.audio.play_redirection_enable
    boolean    是否开启播音重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policies.audio.play_classification
    string    播音场景。取值为：
    无损播音：LossLess。
    语音通话：Speech Call。
    音乐播音：Music Play。
    自动识别：Automatic Identification。
  policies.audio.play_quality
    string    播音质量。取值为：
    低：Low。
    中：Middle。
    高：High
  policies.audio.play_denoising
    string    播音降噪。取值为：
    不开启降噪：Disable Denoising。
    开启降噪，最小值为-100，最大值为-5，中间取值，间隔为5的递增序列。如：-100、-95、-90、-85等。
  policies.audio.play_agc
    string    播音增益。取值为：不开启增益：Disable AGC。开启增益，最小值为4000，最大值为32000，中间取值，从10000开始间隔为1000的递增序列。如：4000、6000、8000、10000、11000、12000、13000等。
  policies.audio.play_crc
    string    播音设置冗余。取值为：
    不开启冗余：Disable CRC。
    开启冗余：Enable CRC。
  policies.audio.play_device_mode
    string    播音设置模式。取值为：
    播音设备共享模式：Play Device In Shared Mode。
    播音设备独占模式：Play Device In Exclusive Mode。
  policies.audio.play_delay_threshold
    string    播音控制时延阈值。取值为：最小值为160，最大值为2500。中间取值，400以下为40的递增序列，1000以下为50的递增序列。从高到低为：2500、2000、1800、1500、1200、1000、950、900、850等。
  policies.audio.play_amplitude_threshold
    string    播音检测振幅阈值。取值为：2048、4096、5120、6144、7168、8192。
  policies.audio.play_prefill_data
    string    播音音乐预充数据。取值为：不预充：Do Not Prefill Data。预充取值：最小值为50，最大值为2000，250以前为50的递增序列，500以前为100的递增序列。从高到低取值如：2000、1500、1000、500、400、300、250。
  policies.audio.record_redirection_enable
    boolean    是否开启录音重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policies.audio.record_classification
    string    录音场景。取值为：
    无损录音：LossLess。
    语音通话：Speech Call。
    音乐录音：Music Record。
    自动识别：Automatic Identification。
  policies.audio.record_quality
    string    录音质量。取值为：
    低：Low。
    中：Middle。
    高：High。
  policies.audio.record_denoising
    string    录音降噪。取值为：
    不开启降噪：Disable Denoising。
    开启降噪，最小值为-100，最大值为-5，中间取值，间隔为5的递增序列。如：-100、-95、-90、-85等。
  policies.audio.record_agc
    string    录音增益。取值为：不开启增益：Disable AGC。开启增益，最小值为4000，最大值为32000，中间取值，从10000开始间隔为1000的递增序列。如：4000、6000、8000、10000、11000、12000、13000等。
  policies.audio.record_crc
    string    录音设置冗余。取值为：
    不开启冗余：Disable CRC。
    开启冗余：Enable CRC。
  policies.audio.record_device_mode
    string    录音设置模式。取值为：
    播音设备共享模式：Record Device In Shared Mode。
    播音设备独占模式：Record Device In Exclusive Mode。
  policies.audio.record_delay_threshold
    string    录音控制时延阈值。取值为：最小值为160，最大值为2500。中间取值，400以下为40的递增序列，1000以下为50的递增序列。从高到低为：2500、2000、1800、1500、1200、1000、950、900、850等。
  policies.audio.record_amplitude_threshold
    string    录音检测振幅阈值。取值为：2048、4096、5120、6144、7168、8192。
  policies.client.automatic_reconnection_interval
    integer    自动重连间隔（秒）。取值范围为[1-50]。默认：5。
  policies.client.session_persistence_time
    integer    自动重连会话保持时长（秒）。取值范围为[0-180]。默认：180。
  policies.client.autoclose_monitor_after_locked
    boolean    锁屏后自动关闭本地显示器。取值为：
    false：表示关闭。
    true：表示开启。
  policies.client.autoclose_monitor_options.autoclose_monitor_wait_time
    integer    自动关闭显示器等待时间。取值范围为[10-600000]。默认：300。
  policies.client.forbid_screen_capture
    boolean    防截屏策略开关。
    false：表示关闭。
    true：表示开启。
  policies.client.client_machine_join_domain
    boolean    终端机器加域校验开关。
    false：表示关闭。
    true：表示开启。
  policies.client.client_type.client_type_limit
    boolean    是否开启终端类型登录管控。
    false：表示关闭。
    true：表示开启。
  policies.client.client_type.options.sc_type_window
    boolean    是否勾选Windows客户端。取值为：
    false：表示未勾选。
    true：表示勾选。
  policies.client.client_type.options.sc_type_mac
    boolean    是否勾选macOS客户端。取值为：
    false：表示未勾选。
    true：表示勾选。
  policies.client.client_type.options.sc_type_android
    boolean    是否勾选Android客户端。取值为：
    false：表示未勾选。
    true：表示勾选。
  policies.client.client_type.options.sc_type_linux
    boolean    是否勾选Linux客户端。取值为：
    false：表示未勾选。
    true：表示勾选。
  policies.client.client_type.options.sc_type_h5
    boolean    是否勾选Web客户端。取值为：
    false：表示未勾选。
    true：表示勾选。
  policies.client.client_type.options.sc_type_ios
    boolean    是否勾选ios客户端。取值为：
    false：表示未勾选。
    true：表示勾选。
  policies.client.client_type.options.sc_type_harmony_os
    boolean    是否勾选鸿蒙客户端。取值为：
    false：表示未勾选。
    true：表示勾选。
  policies.client.client_type.options.tc_type_all
    boolean    是否勾选全部硬件终端。取值为：
    false：表示未勾选。
    true：表示勾选。
  policies.display.display_level
    string    显示级别。取值为：
    LEVEL1：表示等级1。
    LEVEL2：表示等级2。
    LEVEL3：表示等级3。
    LEVEL4：表示等级4（默认/推荐）。
    LEVEL5：表示等级5。
    LEVEL6：表示画质优先。
    LEVEL7：表示流畅优先。
    LEVEL8：表示自定义。
  policies.display.options.display_bandwidth
    integer    带宽（Kbps）。取值范围为[256-25000]。默认：20000。
  policies.display.options.frame_rate
    integer    帧率（fps）。取值范围为[1-60]。默认：25。
  policies.display.options.video_frame_rate
    integer    视频帧率（fps）。取值范围为[1-60]。默认：30。
  policies.display.options.min_image_cache
    integer    图像缓存最低容量（MB）。取值范围[0-300]，默认：200。
  policies.display.options.smoothing_factor
    integer    有损压缩识别阈值。取值范围为[0-255]。默认：60。
  policies.display.options.lossless_compression_mode
    string    无损压缩模式。取值为：
    Basic Compression：表示初级压缩。
    Deep Compression：表示深度压缩。
  policies.display.options.deep_compression_options.deep_compression_level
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
  policies.display.options.lossy_compression_quality
    integer    有损压缩质量。取值范围为[20-100]。默认：85。
  policies.display.options.color_enhancement_enable
    boolean    办公场景色彩增强：取值为：
    false：表示关闭。
    true：表示开启。
  policies.display.options.quality_bandwidth_first
    string    质量或带宽优先。取值为：
    Quality First：表示初级压缩。
    Bandwidth First：表示深度压缩。
  policies.display.options.video_bit_rate_options.average_video_bit_rate
    integer    视频平均码率（Kbps）。取值范围为[256-100000]。默认：18000。
  policies.display.options.peak_video_bit_rate
    integer    视频峰值码率（Kbps）。取值范围为[256-100000]。默认：18000。
  policies.display.options.video_quality_options.average_video_quality
    integer    视频平均质量。取值范围为[5-59]。默认：15。
  policies.display.options.video_quality_options.lowest_video_quality
    integer    视频最低质量。取值范围为[5-69]。默认：25。
  policies.display.options.video_quality_options.highest_video_quality
    integer    视频最高质量。取值范围为[1-59]。默认：7。
  policies.display.options.gop_size
    integer    GOP大小。取值范围为[0-65535]。默认：100。
  policies.display.options.encoding_preset
    string    编码预置。取值为：
    预置1：Preset 1。
    预置2：Preset 2。
    预置3：Preset 3。
    预置4：Preset 4。
    预置5：Preset 5。
    预置6：Preset 6。
    预置7：Preset 7。
  policies.display.rendering_acceleration_enable
    boolean    是否开启渲染加速。取值为：
    false：表示关闭。
    true：表示开启。
  policies.display.rendering_acceleration_options.video_acceleration_enhancement_enable
    boolean    视频加速增强配置。取值为：
    false：表示关闭。
    true：表示开启。
  policies.display.rendering_acceleration_options.video_optimization_enable
    boolean    是否开启视频场景优化。取值为：
    false：表示关闭。
    true：表示开启。
  policies.display.rendering_acceleration_options.gpu_color_optimization_enable
    boolean    是否开启GPU色彩优化。取值为：
    false：表示关闭。
    true：表示开启。
  policies.display.rendering_acceleration_options.video_recognition_threshold
    integer    视频识别阈值。取值范围为[0-500]。默认：10。
  policies.display.rendering_acceleration_options.frame_rate_statistical_length
    integer    帧率统计长度。取值范围为[2-100]。默认：4。
  policies.display.rendering_acceleration_options.image_quality_threshold
    integer    图像质量阈值。取值范围为[0-100]。默认：0。
  policies.display.rendering_acceleration_options.refresh_frequency_threshold
    integer    刷新率阈值。取值范围为[1-100]。默认：3。
  policies.display.rendering_acceleration_options.exiting_video_area_threshold
    integer    退出视频区域阈值。取值范围为[0-100]。默认：8。
  policies.display.rendering_acceleration_options.min_video_width
    integer    识别为视频的最小宽。取值范围为[0-1280]。默认：191。
  policies.display.rendering_acceleration_options.min_video_length
    integer    识别为视频的最小高。取值范围为[0-1280]。默认：191。
  policies.display.rendering_acceleration_options.single_frame_natural_percentage
    string    单帧自然图像块占比阈值。取值范围为[0.000001-1]。默认：0.3。
  policies.display.rendering_acceleration_options.cyclical_natural_images_number
    integer    周期自然图像数目占比阈值。取值范围为[0-100]。默认：2。
  policies.display.rendering_acceleration_options.non_natural_image_percentage
    string    非自然图面积占比阈值。取值范围为[0.000001-1]。默认：0.85。
  policies.display.rendering_acceleration_options.non_natural_images_number
    integer    非自然图数目占比阈值。取值范围为[0-100]。默认：25。
  policies.display.adaptive_bitrate_control_enable
    boolean    是否开启自适应流控。取值为：
    false：表示关闭。
    true：表示开启。
  policies.display.adaptive_bitrate_control_options.peak_bandwidth_suppression_enable
    boolean    峰值带宽抑制：取值为：
    false：表示关闭。
    true：表示开启。
  policies.display.adaptive_bitrate_control_options.expected_average_network_latency
    integer    网络平均期望延时。取值范围为[1-2000]。默认：160。
  policies.display.adaptive_bitrate_control_options.network_latency_threshold1
    integer    网络延时阈值1（ms）。取值范围为[1-2000]。默认：160。
  policies.display.adaptive_bitrate_control_options.network_latency_threshold2
    integer    网络延时阈值2（ms）。取值范围为[1-2000]。默认：300。
  policies.display.adaptive_bitrate_control_options.min_dynamic_frame_rate
    integer    最小动态帧率（fps）。取值范围为[1-60]。默认：17。
  policies.display.adaptive_bitrate_control_options.min_dynamic_frame_rate_lv1
    integer    最小动态帧率Lv1（fps）。取值范围为[1-60]。默认：17。
  policies.display.adaptive_bitrate_control_options.min_dynamic_frame_rate_lv2
    integer    最小动态帧率Lv2（fps）。取值范围为[1-60]。默认：10。
  policies.display.adaptive_bitrate_control_options.rtt_threshold
    integer    帧率控制参数1。取值范围为[0-1000]。默认：20。
  policies.display.adaptive_bitrate_control_options.min_add_framerate
    integer    帧率控制参数2。取值范围为[0-120]。默认：8。
  policies.display.adaptive_bitrate_control_options.max_add_framerate
    integer    帧率控制参数3。取值范围为[0-120]。默认：20。
  policies.display.adaptive_bitrate_control_options.sub_framerate
    integer    帧率控制参数4。取值范围为[0-120]。默认：25。
  policies.display.adaptive_bitrate_control_options.adaptive_bandwidth_lower_limit
    integer    自适应带宽下限。取值范围为[100-20000]。默认：500。
  policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_lower_limit
    integer    自适应有损压缩质量下限。取值范围为[1-100]。默认：60。
  policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_upper_limit
    integer    自适应有损压缩质量上限。取值范围为[1-100]。默认：85。
  policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_increase_limit
    integer    自适应有损压缩质量增限。取值范围为[1-100]。默认：5。
  policies.display.adaptive_bitrate_control_options.adaptive_compression_quality_decrease_limit
    integer    自适应有损压缩质量减限。取值范围为[1-100]。默认：10。
  policies.display.adaptive_bitrate_control_options.adaptive_average_quality_lower_limit
    integer    自适应视频平均质量下限。取值范围为[5-50]。默认：15。
  policies.display.adaptive_bitrate_control_options.adaptive_average_quality_upper_limit
    integer    自适应视频平均质量上限。取值范围为[5-50]。默认：25。
  policies.display.adaptive_bitrate_control_options.adaptive_average_quality_increase_limit
    integer    自适应视频平均质量增限。取值范围为[1-50]。默认：3。
  policies.display.adaptive_bitrate_control_options.adaptive_average_quality_decrease_limit
    integer    自适应视频平均质量减限。取值范围为[1-50]。默认：1。
  policies.display.adaptive_bitrate_control_options.adaptive_min_quality_lower_limit
    integer    自适应视频最低质量下限。取值范围为[5-69]。默认：25。
  policies.display.adaptive_bitrate_control_options.adaptive_min_quality_upper_limit
    integer    自适应视频最低质量上限。取值范围为[5-69]。默认：30。
  policies.display.adaptive_bitrate_control_options.adaptive_min_quality_increase_limit
    integer    自适应视频最低质量增限。取值范围为[1-50]。默认：3。
  policies.display.adaptive_bitrate_control_options.adaptive_min_quality_decrease_limit
    integer    自适应视频最低质量减限。取值范围为[1-50]。默认：1。
  policies.display.video_card_memory_size
    integer    显卡缓存（MB）。取值范围为[0-64]。默认：64。
  policies.display.configuration1_enable
    boolean    是否开启配置项1。取值为：
    false：表示关闭。
    true：表示开启。
  policies.display.driver_delegation_mode_enable
    boolean    是否开启驱动托管模式。取值为：
    false：表示关闭。
    true：表示开启。
  policies.display.driver_delegation_latency
    integer    驱动托管延时（*30ms）。取值范围为[1-100]。默认：80。
  policies.display.video_latency
    integer    驱动托管视频延时（*30ms）。取值范围为[1-100]。默认：80。
  policies.display.change_resolution_vm
    boolean    计算机修改分辨率：取值为：
    false：表示关闭。
    true：表示开启。
  policies.display.application_recognition
    string    应用感知配置。长度不能超过1024个字符。
  policies.display.duplicate_display_enable
    boolean    同屏显示。取值为：
    false：表示关闭。
    true：表示开启。
  policies.display.default_mapping_order
    string    默认屏幕映射顺序。默认：1,2,3,4。
  policies.display.duplicate_display_mode
    string    同屏显示模式。取值为：
    One-to-One：表示仅支持单路。
    One-to-Many：表示支持多路。
  policies.file_and_clipboard.file_redirection.redirection_mode
    string    文件重定向。取值为：
    DISABLED：表示禁用。（默认）
    READ_ONLY：表示只读。
    READ_AND_WRITE：表示读写。
  policies.file_and_clipboard.file_redirection.options.fluid_control_switch_enable
    boolean    是否开启流控开关。取值为：
    false：表示关闭。
    true：表示开启。
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.good_network_latency
    integer    网络优的延时阈值（ms）。取值范围为[1-1000]。默认：30。
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.normal_network_latency
    integer    网络一般的延时阈值（ms）。取值范围为[1-1000]。默认：70。
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.poor_network_latency
    integer    网络差的延时阈值（ms）。取值范围为[1-1000]。默认：100。
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.reducing_step
    integer    降速步伐（KB）。取值范围为[1-100]。默认：20。
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.slow_increasing_step
    integer    慢增速步伐（KB）。取值范围为[1-100]。默认：10。
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.quick_increasing_step
    integer    快增速步伐（KB）。取值范围为[1-100]。默认：20。
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.start_speed
    integer    传输初始速度（KB/s）。取值范围为[1-10240]。默认：1024。
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_block_size
    integer    测速块大小（KB）。取值范围为[64-1024]。默认：64。
  policies.file_and_clipboard.file_redirection.options.fluid_control_options.test_time_gap
    integer    测速块时间间隔（ms）。取值范围为[1000-100000]。默认：10000。
  policies.file_and_clipboard.file_redirection.options.compression_switch_enable
    boolean    是否开启压缩开关。取值为：
    false：表示关闭。
    true：表示开启。
  policies.file_and_clipboard.file_redirection.options.compression_switch_options.compression_threshold
    integer    压缩阈值（Byte）。取值范围为[0-10240]。默认：512。
  policies.file_and_clipboard.file_redirection.options.compression_switch_options.minimum_compression_rate
    integer    最小压缩率。取值范围为[0-1000]。默认：900。
  policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_enable
    boolean    是否开启Linux支持设置文件大小。取值为：
    false：表示关闭。
    true：表示开启。
  policies.file_and_clipboard.file_redirection.options.linux_file_size_supported_options.linux_file_size_supported_threshold
    integer    Linux设置文件大小阈值（Byte）。取值范围为[0-4096]。默认：100。
  policies.file_and_clipboard.file_redirection.options.linux_root_mount_switch_enable
    boolean    是否开启Linux根目录挂载开关。取值为：
    false：表示关闭。
    true：表示开启。
  policies.file_and_clipboard.file_redirection.options.linux_root_dir_list
    string    Linux根目录挂载路径。默认："\var\log"。
  policies.file_and_clipboard.file_redirection.options.linux_file_mount_path
    string    Linux文件系统挂载路径。默认："\media|\Volumes|\swdb\mnt|\home|\storage|\tmp|\run\media"。
  policies.file_and_clipboard.file_redirection.options.linux_fixed_drive_file_system_format
    string    Linux固定驱动器文件系统格式。
  policies.file_and_clipboard.file_redirection.options.linux_removable_drive_file_system_format
    string    Linux可移动驱动器文件系统格式。默认："vfat|ntfs|msdos|fuseblk|sdcardfs|exfat|fuse.fdredir|lifs"。
  policies.file_and_clipboard.file_redirection.options.linux_cdrom_drive_file_system_format
    string    Linux光盘驱动器文件系统格式。默认："cd9660|iso9660|udf"。
  policies.file_and_clipboard.file_redirection.options.linux_network_drive_file_system_format
    string    Linux网络驱动器文件系统格式。默认："smbfs|afpfs|cifs"。
  policies.file_and_clipboard.file_redirection.options.path_separator
    string    路径分隔符。默认："|"。
  policies.file_and_clipboard.file_redirection.options.fixed_drive_enable
    boolean    是否开启固定驱动器（如: 本地磁盘）。取值为：
    false：表示关闭。
    true：表示开启。
  policies.file_and_clipboard.file_redirection.options.removable_drive_enable
    boolean    是否开启可移除驱动器（如: U盘）。取值为：
    false：表示关闭。
    true：表示开启。
  policies.file_and_clipboard.file_redirection.options.cd_rom_drive_enable
    boolean    是否开启光盘驱动器。取值为：
    false：表示关闭。
    true：表示开启。
  policies.file_and_clipboard.file_redirection.options.network_drive_enable
    boolean    是否开启网络驱动器。取值为：
    false：表示关闭。
    true：表示开启。
  policies.file_and_clipboard.file_redirection.vm_send_file_client
    boolean    是否开启发送文件（虚机到客户端）。取值为：
    false：表示关闭。
    true：表示开启。
  policies.file_and_clipboard.file_redirection.redirection_send_file_options.read_write_speed
    integer    读写速度（Kbps）。取值范围为[0-2147483647]。默认：0。
  policies.file_and_clipboard.clip_length_limit_flag_c2s
    boolean    剪切板长度表示。
  policies.file_and_clipboard.clip_length_limit_c2s
    integer    剪切板客户端长度。
  policies.file_and_clipboard.clip_length_limit_flag_s2c
    boolean    剪切板长度表示。
  policies.file_and_clipboard.clip_length_limit_s2c
    integer    剪切板客户端长度。
  policies.file_and_clipboard.fd_mobile_client_redir_enable
    boolean    移动客户端文件重定向：取值为：
    false：表示关闭。
    true：表示开启。
  policies.file_and_clipboard.clipboard_redirection
    string    剪切板重定向。取值为：
    DISABLED：表示禁用。（默认）
    SERVER_TO_CLIENT_ENABLED：表示开启服务端到客户端。
    CLIENT_TO_SERVER_ENABLED：表示开启客户端到服务端。
    TWO_WAY_ENABLED：表示开启双向。
  policies.file_and_clipboard.clipboard_redirection_options.rich_text_redirection_enable
    boolean    是否开启剪切板富文本重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policies.file_and_clipboard.clipboard_redirection_options.clipboard_file_redirection_enable
    boolean    是否开启剪切板文件重定向。取值为：
    false：表示关闭。
    true：表示开启。
  policies.session.vdi.auto_lock_enable
    boolean    是否开启自动锁屏。取值为：false：表示关闭。true：表示开启。
  policies.session.vdi.auto_lock_options.auto_lock_minutes
    integer    锁屏等待时间（分钟）。取值范围为[3-86400]。默认：10。
  policies.session.vdi.auto_lock_options.auto_disconnect
    string    自动断开或注销。取值为：AUTO_DISCONNECT：自动断开。AUTO_LOGOUT：自动注销。DISABLED：已禁用。（默认）AUTO_RESTART：自动重启。AUTO_STOP：自动停止。HIBERNATE:休眠。
  policies.session.vdi.auto_lock_options.options.auto_disconnect_minutes
    integer    断开或注销等待时间（分钟）。取值范围为[1-86400]。默认：1440。
  policies.session.vdi.disconnect_logout_enable
    integer    是否开启断开后自动注销。取值为：0：表示关闭。1：表示开启。
  policies.session.vdi.disconnect_logout_options.disconnect_logout_minutes
    integer    断开后自动注销等待时间（分钟）。取值范围为[3-86400]。默认：10。
  policies.session.vdi.disconnect_hibernate_enable
    boolean    是否开启断开后自动注销。取值为：0：表示关闭。1：表示开启。
  policies.session.vdi.disconnect_hibernate_options.disconnect_hibernate_minutes
    integer    断连休眠时间。
  policies.session.vdi.no_operation_hibernate_enable
    boolean    是否开启断开后自动注销。取值为：0：表示关闭。1：表示开启。
  policies.session.vdi.no_operation_hibernate_options.no_operation_hibernate_minutes
    integer    策略组ID。
  policies.session.vdi.ignore_power_status
    boolean    强制电源管理。
  policies.session.self_help_console
    boolean    是否开启自助维护台抢占登录。取值为：false：表示关闭。true：表示开启。
  policies.session.disconnect_on_lock_flag
    boolean    是否锁屏后断开。
  policies.session.auto_lock_start_time
    string    锁定生效开始时间，格式 hh:mm:ss。
  policies.session.auto_lock_end_time
    string    锁定生效时间，格式 hh:mm:ss。
  policies.session.is_lock_screen_on_disconnect
    boolean    是否断连锁屏。
  policies.virtual_channel.virtual_channel_control_enable
    boolean    是否开启虚拟通道策略设置。取值为：false：表示关闭。true：表示开启。
  policies.virtual_channel.options.custom_virtual_channel_name
    string    自定义虚拟通道注册名。目前仅支持ASCII码字符，长度不能超过65535个字符。
  policies.virtual_channel.options.virtual_channel_plugin_details
    string    虚拟通道下载配置信息，需Base64加密。加密前目前仅支持ASCII码字符，长度不能超过65535个字符。
  policies.virtual_channel.options.third_party_plugin_name
    string    第三方插件名称，长度不能超过65535个字符。
  policies.watermark.watermark_enable
    boolean    是否开启水印策略设置。取值为：false：表示关闭。true：表示开启。
  policies.watermark.options.show_style
    string    展示方式。取值为：FIXED：固定位置。RANDOM：随机运动。
  policies.watermark.options.color
    string    颜色。格式：RRGGBB。默认：2a2a2a。
  policies.watermark.options.font_size
    integer    字体大小。取值范围为[1-200]。默认：30。
  policies.watermark.options.opacity_setting
    string    不透明度（%）。取值范围为[0-100]。默认："12.5"。
  policies.watermark.options.content_item_count
    integer    条目数量。取值范围为[1-30]。默认：1。
  policies.watermark.options.display_format
    string    水印内容显示格式。
  policies.watermark.options.lean
    integer    倾斜度。取值范围为[-90-90]。默认：-45。
  policies.watermark.options.content_customized
    string    自定义内容。内容不得带有类似'>'的特殊字符。
  policies.watermark.options.content_color
    string    内容颜色。
  policies.watermark.options.watermark_security_access
    boolean    安全优先开关。
  policies.watermark.options.user_extend_info_switch
    boolean    用户扩展信息开关。false：表示关闭。true：表示开启。
  policies.watermark.options.user_extend_info
    string    用户扩展信息。
  policies.keyboard_mouse.mouse_feedback
    string    虚拟机鼠标回馈。取值为：
    SELFADAPTION：自适应鼠标回馈。
    FORCE：强制鼠标回馈。
    CLOSE：关闭鼠标回馈。
  policies.keyboard_mouse.mouse_simulation_mode
    string    虚拟机鼠标模拟方式。取值为：
    ABSOLUTE_POSITION：绝对位置模拟。
    RELATIVE_POSITION：相对位置模拟。
  policies.keyboard_mouse.external_cursor_feedback
    boolean    虚拟机外部光标反馈。取值为：
    false：表示关闭。
    true：表示开启。
  policies.keyboard_mouse.selfhelp_console_enable
    boolean    自助维护台抢占登录。取值为：
    false：表示关闭。
    true：表示开启。
  policies.keyboard_mouse.client_mouse_send_interval
    integer    客户端鼠标发送间隔。取值范围为[1-30]。默认：30。
  policies.keyboard_mouse.windows_client_keyboard_mode
    string    Windows客户端键盘模式。取值为：
    GLOBAL：Windows客户端键盘全局模式。（默认）
    WINDOW：Windows客户端键盘窗口模式。
  policies.keyboard_mouse.windows_client_mouse_mode
    string    Windows客户端鼠标模式。取值为：
    GLOBAL：Windows客户端鼠标全局模式。
    WINDOW：Windows客户端鼠标窗口模式。（默认）
  policies.keyboard_mouse.linux_client_keyboard_mode
    string    Linux客户端键盘模式。取值为：
    EVENT：Linux客户端键盘事件模式。（默认）
    GRAPH：Linux客户端键盘图形模式。
  policies.keyboard_mouse.linux_client_mouse_mode
    string    Linux客户端鼠标模式。取值为：
    EVENT：Linux客户端鼠标事件模式。（默认）
    GRAPH：Linux客户端鼠标窗口模式。
  policies.keyboard_mouse.special_keyboard
    boolean    特殊键盘。取值为：
    false：表示关闭。
    true：表示开启。
  policies.keyboard_mouse.joy_stick_flag
    boolean    游戏操纵杆。取值为：
    false：表示关闭。
    true：表示开启。
  policies.seamless.seamless_enable
    boolean    是否开启通用音视频开关。取值为：
    false：表示关闭。
    true：表示开启。
  policies.seamless.options.seamless_apply_path
    string    软件路径。长度不能超过1000个字符。
  policies.personalized_data_mgmt.personalized_data_mgmt_path
    string    个性化数据管理路径。
  policies.personalized_data_mgmt.user_data_roaming_enable
    boolean    用户数据漫游。
  policies.personalized_data_mgmt.user_data_roaming_options.profile_streaming_enable
    boolean    配置文件流式处理启用。
  policies.personalized_data_mgmt.user_data_roaming_options.roamed_files_local_path
    string    漫游文件本地路径。
  policies.personalized_data_mgmt.user_data_roaming_options.exclude_folders_path
    string    排除文件夹路径。
  policies.personalized_data_mgmt.user_data_roaming_options.roaming_registry_method
    string    排除文件夹路径。
  policies.personalized_data_mgmt.user_data_roaming_options.roaming_registry_path
    string    漫游注册路径。
  policies.personalized_data_mgmt.user_folder_redirection_enable
    boolean    启用用户文件夹重定向。
  policies.personalized_data_mgmt.user_folder_redirection_options.restore_local_directories_enable
    boolean    还原本地目录启用。
  policies.personalized_data_mgmt.user_folder_redirection_options.appData_roaming_enale
    boolean    应用数据漫游启用。
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_desktop
    boolean    桌面重定向。
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_start_menu
    boolean    开始菜单。
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_documents
    boolean    文档。
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_pictures
    boolean    照片。
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_music
    boolean    音乐。
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_videos
    boolean    录音。
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_favorites
    boolean    最爱。
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_contacts
    boolean    录音。
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_downloads
    boolean    下载。
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_links
    boolean    链接。
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_searches
    boolean    查找。
  policies.personalized_data_mgmt.user_folder_redirection_options.redirec_saved_games
    boolean    游戏存储。
  policies.personalized_data_mgmt.logoff_delete_user_configuration
    boolean    启用用户文件夹重定向。
  policies.personalized_data_mgmt.network_drive_mapping_enable
    boolean    启用用户文件夹重定向。
  policies.personalized_data_mgmt.network_drive_mapping_options.network_drive_mapping_path
    string    网络驱动器映射路径。
  policies.personalized_data_mgmt.network_drive_mapping_options.drive_letter
    string    排除文件夹路径。
  policies.custom.custom_configuration1_enable
    boolean    自定义配置启用。
  policies.custom.options.custom_configuration1_rule
    string    自定义配置规则。
  policies.record_audit.enable
    boolean    是否开启录屏审计。取值为：
    false：表示关闭。
    true：表示开启。
  policies.record_audit.rules.rule.record_type
    string    录制类型。取值为：
    whole：表示全程录屏。
    interval：表示间隔录屏。
    userOperations：表示用户操作录屏。
    sessionMonitoring：监听会话生命周期录屏。
  policies.record_audit.rules.rule.interval_record_start_time
    string    间隔录制开始时间，仅录制类型为interval时有效 "hh:mm"。
  policies.record_audit.rules.rule.interval_record_end_time
    string    间隔录制结束时间，仅录制类型为interval时有效格式 "hh:mm"。
  policies.record_audit.rules.rule.op_type
    string    操作触发类型，仅录制类型为userOperations时有效。取值为：
    input：表示用户输入内容即启动录屏。
    filecopy：表示用户拷贝文件即启动录屏。
  policies.record_audit.rules.rule.audio_record
    boolean    是否开启音频录制开关。取值为：
    false：表示关闭。
    true：表示开启。
  policies.record_audit.rules.rule.fps
    string    录制帧率。取值为：2/5/10/15。
  policies.record_audit.rules.rule.duration
    string    录制视频单文件时长（分钟）。取值为：10/20/30/60。
  policies.record_audit.rules.rule.resolution
    string    分辨率设置。取值为：720P/1080P/original。
  policies.record_audit.rules.rule.event_enable
    boolean    是否启动关键事件审计。取值为：
    false：表示关闭。
    true：表示开启。
  policies.record_audit.rules.rule.file_suffix
    string    文件后缀，多个用"|"分隔。
  policies.record_audit.rules.rule.regit_paths
    string    注册表路径，多个用"|"分隔。
  policies.record_audit.rules.rule.app_filter_type
    string    应用过滤类型，black（黑名单）或者white（白名单）二选一。
  policies.record_audit.rules.rule.app_white_list
    string    APP开启/关闭白名单，仅监控配置的白名单应用列表。
  policies.record_audit.rules.rule.app_black_list
    string    APP开启/关闭黑名单，忽略黑名单里面的应用列表。
  policies.record_audit.storage_type
    string    存储类型。取值为：
    OBS：OBS桶类型。
    SFTP：SFTP对接类型。
  policies.record_audit.obs_bucket_source
    string    OBS桶来源。取值为：
    AUTO_CREATE：自动创建。
    CREATED：已创建的。
  policies.record_audit.obs_bucket_name
    string    obs 桶名。
  policies.record_audit.retention_duration
    integer    录屏文件保留时长（天）。取值为1~180天，0 表示永久保留。
  policies.record_audit.reminder_frequency
    integer    登录时，录屏审计提醒频率（天/次）。取值为1~30天，0 表示每次登录都提醒。
  policies.cloud_storage.cloud_storage_enable
    boolean    是否开启云存储。取值为：
    false：表示关闭。
    true：表示开启。
  policies.cloud_storage.options.cloud_storage_rule
    string    挂盘路径。json格式，长度不能超过500000个字符。
  policies.user_profile.user_profile_enable
    boolean    是否开启UPM配置。取值为：
    false：表示关闭。
    true：表示开启。
  policies.user_profile.options.user_profile_rule
    string    配置项内容。json格式
  policies.user_profile.options.redir_exclude_common_folders
    string    排除常用文件夹。json格式
  policies.user_profile.options.redir_exclude_copy0s
    string    禁止自定义文件夹/copy base = 0,copy back = 0。json格式
  policies.user_profile.options.redir_exclude_copy1s
    string    禁止自定义文件夹/copy base = 0,copy back = 1。json格式
  policies.user_profile.options.redir_exclude_copy2s
    string    禁止自定义文件夹/copy base = 1,copy back = 0。json格式
  policies.user_profile.options.redir_exclude_copy3s
    string    禁止自定义文件夹/copy base = 1,copy back = 1。json格式
  policies.user_profile.options.redir_exclude_includes
    string    允许自定义文件夹 json格式
  policies.domain_control.default_enabled
    boolean    默认开关
  policies.domain_control.domain_rules
    string    域名
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
