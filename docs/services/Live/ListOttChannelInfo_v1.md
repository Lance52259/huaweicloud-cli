# ListOttChannelInfo

查询频道信息，支持批量查询。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/ott/channels`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --app_name
    optional    string    query    组名或应用名
  --domain
    optional    string    query    推流域名
  --id
    optional    string    query    频道ID
  --limit
    optional    integer    query    每页记录数，取值范围[1,100]，默认值10
  --offset
    optional    integer    query    偏移量。表示从此偏移量开始查询，offset大于等于0
```

## 请求示例

1. 执行 `hcloud Live ListOttChannelInfo/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListOttChannelInfo/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "domain": "value",
    "id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Live ListOttChannelInfo/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总频道数
  channels.[N].domain
    string    频道推流域名
  channels.[N].app_name
    string    组名或应用名
  channels.[N].id
    string    频道ID。频道唯一标识，为必填项。
  channels.[N].name
    string    频道名。可选配置
  channels.[N].state
    string    频道状态
    - ON：频道下发成功后，自动启动拉流、转码、录制等功能
    - OFF：仅保存频道信息，不启动频道
  channels.[N].mode
    string    频道模式
    ADD_CDN：一站式服务，源站和CDN绑在一起（默认）
    ONLY_OS：独立源站服务，CDN和源站解耦
  channels.[N].region
    string    当mode是ONLY_OS时，该字段生效，表示频道所在Region
  channels.[N].input.input_protocol
    string    频道入流协议
    - FLV_PULL
    - RTMP_PUSH
    - HLS_PULL
    - SRT_PULL
    - SRT_PUSH
  channels.[N].input.sources.[N].url
    string    频道源流URL，用于外部拉流
  channels.[N].input.sources.[N].bitrate
    integer    码率。无需直播转码时，此参数为必填项
    
    单位：bps。取值范围：(0,104,857,600]（100Mbps）
  channels.[N].input.sources.[N].width
    integer    分辨率对应宽的值，非必填项
    
    取值范围：0 - 4096（4K）
  channels.[N].input.sources.[N].height
    integer    分辨率对应高的值，非必填项
    
    取值范围：0 - 2160（4K）
  channels.[N].input.sources.[N].enable_snapshot
    boolean    描述是否使用该流做截图
  channels.[N].input.sources.[N].bitrate_for3u8
    boolean    是否使用bitrate来固定码率。默认值：false
  channels.[N].input.sources.[N].passphrase
    string    协议为SRT_PUSH时的加密信息
  channels.[N].input.sources.[N].pbkeylen
    integer    srt加密算法
  channels.[N].input.sources.[N].backup_urls.[N]
    array<string>    备入流地址列表
  channels.[N].input.sources.[N].stream_id
    string    频道为SRT_PULL类型时，拉流地址的Stream ID。
  channels.[N].input.sources.[N].latency
    integer    频道为SRT_PULL类型时的拉流时延。
  channels.[N].input.secondary_sources.[N].url
    string    频道源流URL，用于外部拉流
  channels.[N].input.secondary_sources.[N].bitrate
    integer    码率。无需直播转码时，此参数为必填项
    
    单位：bps。取值范围：(0,104,857,600]（100Mbps）
  channels.[N].input.secondary_sources.[N].width
    integer    分辨率对应宽的值，非必填项
    
    取值范围：0 - 4096（4K）
  channels.[N].input.secondary_sources.[N].height
    integer    分辨率对应高的值，非必填项
    
    取值范围：0 - 2160（4K）
  channels.[N].input.secondary_sources.[N].bitrate_for3u8
    boolean    是否使用bitrate来固定码率。默认值：false
  channels.[N].input.secondary_sources.[N].passphrase
    string    协议为SRT_PUSH时的加密信息
  channels.[N].input.secondary_sources.[N].pbkeylen
    integer    srt加密算法
  channels.[N].input.secondary_sources.[N].backup_urls.[N]
    array<string>    备入流地址列表
  channels.[N].input.secondary_sources.[N].stream_id
    string    频道为SRT_PULL类型时，拉流地址的Stream ID。
  channels.[N].input.secondary_sources.[N].latency
    integer    频道为SRT_PULL类型时的拉流时延。
  channels.[N].input.failover_conditions.input_loss_threshold_msec
    integer    入流停止的时长阈值。到达此阈值后，自动触发主备切换。
    
    单位：毫秒，取值范围：0 - 3600000。
    
    非必填，默认填2000ms。
  channels.[N].input.failover_conditions.input_preference
    string    以主入流URL为第一优先级（PRIMARY）或主备URL平等切换（EQUAL）。
    
    如果是平等切换时，使用的是备URL，不会自动切换至主URL。
    
    非必填，默认值为EQUAL。
  channels.[N].input.max_bandwidth_limit
    integer    当入流协议为HLS_PULL时，需要配置的最大带宽。
    
    用户提供的拉流URL中，针对不同码率的音视频，均会携带带宽参数“BANDWIDTH”。
    - 如果这里配置最大带宽，媒体直播服务从URL拉流时，会选择小于最大带宽且码率最大的音视频流，推流到源站。
    - 如果这里未配置最大带宽，媒体直播服务从URL拉流时，会默认选择“BANDWIDTH”最高的音视频流，推流到源站。
  channels.[N].input.ip_port_mode
    boolean    当推流协议为SRT_PUSH时，如果配置了直推源站，编码器不支持输入streamid，需要打开设置为true
  channels.[N].input.ip_whitelist
    string    SRT_PUSH类型时，客户push ip白名单
  channels.[N].input.scte35_source
    string    广告的scte35信号源。
    
    仅HLS_PULL类型的频道支持此配置，且目前仅支持SEGMENTS。
  channels.[N].input.ad_triggers.[N]
    array<string>    广告触发器配置。
    
    包含如下取值：
    - Splice insert：拼接插入
    - Provider advertisement：提供商广告
    - Distributor advertisement：分销商广告
    - Provider placement opportunity：提供商置放机会
    - Distributor placement opportunity：分销商置放机会
  channels.[N].input.audio_selectors.[N].name
    string    音频选择器的名称。仅支持大小写字母、数字、中划线和下划线。
    
    同一个频道中每个选择器的名称需要唯一。
  channels.[N].input.audio_selectors.[N].selector_settings.audio_language_selection.language_code
    string    语言简称，输入2或3个小写字母的语言代码。
  channels.[N].input.audio_selectors.[N].selector_settings.audio_language_selection.language_selection_policy
    string    语言输出策略。
    
    取值如下：
    - LOOSE：宽松匹配，示例“eng”会优先匹配源流中语言为English的音轨，如果匹配不到，则选择PID最小的音轨。
    - STRICT：严格匹配，示例“eng”会严格匹配源流中语言为English的音轨，如果匹配不到，媒体直播服务会自动补齐一个静音分片，当终端使用此音频选择器播放视频时，会静音播放。
  channels.[N].input.audio_selectors.[N].selector_settings.audio_pid_selection.pid
    integer    设置PID的值
  channels.[N].input.audio_selectors.[N].selector_settings.audio_hls_selection.name
    string    hls音频选择器名
  channels.[N].input.audio_selectors.[N].selector_settings.audio_hls_selection.group_id
    string    hls音频选择器gid
  channels.[N].encoder_settings.[N].template_id
    string    转码模板ID
  channels.[N].record_settings.rollingbuffer_duration
    integer    最大回看录制时长。在此时间段内会连续不断的录制，为必选项
    
    单位：秒。取值为“0”时，表示不支持录制；最大支持录制14天
  channels.[N].endpoints.[N].hls_package.[N].id
    string    package唯一标识id，由服务创建并在查询时返回，修改endpoints时需要携带。
  channels.[N].endpoints.[N].hls_package.[N].url
    string    客户自定义的拉流地址，包括方法、域名、路径
  channels.[N].endpoints.[N].hls_package.[N].stream_selection.[N].key
    string    拉流URL中用于码率过滤的参数
  channels.[N].endpoints.[N].hls_package.[N].stream_selection.[N].max_bandwidth
    integer    最大码率，单位：bps
    
    取值范围：0 - 104,857,600（100Mbps）
  channels.[N].endpoints.[N].hls_package.[N].stream_selection.[N].min_bandwidth
    integer    最小码率，单位：bps
    
    取值范围：0 - 104,857,600（100Mbps）
  channels.[N].endpoints.[N].hls_package.[N].hls_version
    string    HLS版本号
  channels.[N].endpoints.[N].hls_package.[N].segment_duration_seconds
    integer    频道输出分片的时长，为必选项
    
    单位：秒。取值范围：1-10
    > 修改分片时长会影响已录制内容的时移和回看服务，请谨慎修改！
  channels.[N].endpoints.[N].hls_package.[N].playlist_window_seconds
    integer    频道直播返回分片的窗口长度，为频道输出分片的时长乘以数量后得到的值。实际返回的分片数不小于3个。
    
    单位：秒。取值范围：0 - 86400（24小时转化成秒后的取值）
  channels.[N].endpoints.[N].hls_package.[N].encryption.key_rotation_interval_seconds
    integer    密钥缓存时间。如果密钥不变，默认缓存七天。
    
    请注意：目前为保留字段，不支持配置。
  channels.[N].endpoints.[N].hls_package.[N].encryption.encryption_method
    string    加密方式。
    
    请注意：目前为保留字段，不支持配置。
  channels.[N].endpoints.[N].hls_package.[N].encryption.level
    string    取值如下：
    - content：一个频道对应一个密钥
    - profile：一个码率对应一个密钥
    
    默认值：content
  channels.[N].endpoints.[N].hls_package.[N].encryption.resource_id
    string    客户生成的DRM内容ID
  channels.[N].endpoints.[N].hls_package.[N].encryption.system_ids.[N]
    array<string>    system_id枚举值。
    
    取值如下：
    * HLS：FairPlay
    * DASH：Widevine、PlayReady
    * MSS：PlayReady
  channels.[N].endpoints.[N].hls_package.[N].encryption.url
    string    获取密钥的DRM地址
  channels.[N].endpoints.[N].hls_package.[N].encryption.speke_version
    string    drm speke 版本号 当前只支持1.0
  channels.[N].endpoints.[N].hls_package.[N].encryption.request_mode
    string    请求模式。
    
    取值如下：
    * direct_http：HTTP(S)直接访问DRM。
    * functiongraph_proxy：FunctionGraph代理访问DRM。
  channels.[N].endpoints.[N].hls_package.[N].encryption.http_headers.[N].key
    string    请求头中key字段名
  channels.[N].endpoints.[N].hls_package.[N].encryption.http_headers.[N].value
    string    请求头中key对应的value值
  channels.[N].endpoints.[N].hls_package.[N].encryption.urn
    string    functiongraph_proxy请求模式需要提供functiongraph的urn。
  channels.[N].endpoints.[N].hls_package.[N].ads
    object    广告配置
  channels.[N].endpoints.[N].hls_package.[N].ext_args
    object    其他额外参数
  channels.[N].endpoints.[N].hls_package.[N].request_args.record.[N].start_time
    string    开始时间
  channels.[N].endpoints.[N].hls_package.[N].request_args.record.[N].end_time
    string    结束时间
  channels.[N].endpoints.[N].hls_package.[N].request_args.record.[N].format
    string    格式
  channels.[N].endpoints.[N].hls_package.[N].request_args.record.[N].unit
    string    单位
  channels.[N].endpoints.[N].hls_package.[N].request_args.timeshift.[N].back_time
    string    时移时长字段名
  channels.[N].endpoints.[N].hls_package.[N].request_args.timeshift.[N].unit
    string    单位
  channels.[N].endpoints.[N].hls_package.[N].request_args.live.[N].delay
    string    时延字段
  channels.[N].endpoints.[N].hls_package.[N].request_args.live.[N].unit
    string    单位
  channels.[N].endpoints.[N].hls_package.[N].ad_marker.[N]
    array<string>    广告标识。
    
    HLS取值：["ENHANCED_SCTE35"]。
  channels.[N].endpoints.[N].hls_package.[N].enable_access
    boolean    当频道mode是ONLY_OS类型时，允许本输出可以直接从源站拉流，默认：false
    true：允许output访问
    false：禁止output访问
  channels.[N].endpoints.[N].hls_package.[N].allow_all_ip_access
    boolean    是否放通所有的IP访问，默认：false
    true：允许所有的IP地址访问，ip_whitelist配置不生效
    false：不允许所有的IP地址访问，ip_whitelist生效，仅在ip_whitelist配置的ip地址才能访问
  channels.[N].endpoints.[N].hls_package.[N].ip_whitelist
    string    当频道类型mode是ONLY_OS类型时，允许直接从源站拉流的IP白名单
  channels.[N].endpoints.[N].hls_package.[N].cdn_identifier_header.key
    string    请求头中key字段名
  channels.[N].endpoints.[N].hls_package.[N].cdn_identifier_header.value
    string    请求头中key对应的value值
  channels.[N].endpoints.[N].hls_package.[N].origin_domain_master
    string    源站分发域名-主region
    跟CreateOttChannelInfoReq.region一致
    满足正则：^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    最大长度255
  channels.[N].endpoints.[N].hls_package.[N].origin_domain_slave
    string    源站分发域名-备region
    满足正则：^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    最大长度255
  channels.[N].endpoints.[N].hls_package.[N].manifest_name
    string    output的索引文件名字
    默认：index
    长度：0-128
    字符集：大小写字母、数字、"-"、"."、"_"，不能有/路径
  channels.[N].endpoints.[N].hls_package.[N].slave_url
    string    客户自定义的拉流地址，包括方法、域名、路径
  channels.[N].endpoints.[N].hls_package.[N].manifest_selection.stream_order
    string    **参数解释**：
    流排序模式
    **约束限制**：
    不涉及
    **取值范围**：
    - ORIGINAL：保持原始顺序，即按照频道配置中转码模板的顺序
    - VIDEO_BITRATE_ASCENDING：按照视频码率升序
    - VIDEO_BITRATE_DESCENDING：按照视频码率降序
  channels.[N].endpoints.[N].hls_package.[N].manifest_selection.min_video_bandwidth
    integer    **参数解释**：
    视频码率过滤的最小码率
    **约束限制**：
    单位：bit/s；取值必须比max_video_bandwidth小
  channels.[N].endpoints.[N].hls_package.[N].manifest_selection.max_video_bandwidth
    integer    **参数解释**：
    视频码率过滤的最大码率
    **约束限制**：
    单位：bit/s；取值必须比min_video_bandwidth大
  channels.[N].endpoints.[N].dash_package.[N].id
    string    package唯一标识id，由服务创建并在查询时返回，修改endpoints时需要携带。
  channels.[N].endpoints.[N].dash_package.[N].url
    string    客户自定义的拉流地址，包括方法、域名、路径
  channels.[N].endpoints.[N].dash_package.[N].stream_selection.[N].key
    string    拉流URL中用于码率过滤的参数
  channels.[N].endpoints.[N].dash_package.[N].stream_selection.[N].max_bandwidth
    integer    最大码率，单位：bps
    
    取值范围：0 - 104,857,600（100Mbps）
  channels.[N].endpoints.[N].dash_package.[N].stream_selection.[N].min_bandwidth
    integer    最小码率，单位：bps
    
    取值范围：0 - 104,857,600（100Mbps）
  channels.[N].endpoints.[N].dash_package.[N].segment_duration_seconds
    integer    频道输出分片的时长，为必选项
    
    单位：秒。取值范围：1-10
    > 修改分片时长会影响已录制内容的时移和回看服务，请谨慎修改！
  channels.[N].endpoints.[N].dash_package.[N].playlist_window_seconds
    integer    频道直播返回分片的窗口长度，为频道输出分片的时长乘以数量后得到的值。实际返回的分片数不小于3个。
    
    单位：秒。取值范围：0 - 86400（24小时转化成秒后的取值）
  channels.[N].endpoints.[N].dash_package.[N].encryption.key_rotation_interval_seconds
    integer    密钥缓存时间。如果密钥不变，默认缓存七天。
    
    请注意：目前为保留字段，不支持配置。
  channels.[N].endpoints.[N].dash_package.[N].encryption.encryption_method
    string    加密方式。
    
    请注意：目前为保留字段，不支持配置。
  channels.[N].endpoints.[N].dash_package.[N].encryption.level
    string    取值如下：
    - content：一个频道对应一个密钥
    - profile：一个码率对应一个密钥
    
    默认值：content
  channels.[N].endpoints.[N].dash_package.[N].encryption.resource_id
    string    客户生成的DRM内容ID
  channels.[N].endpoints.[N].dash_package.[N].encryption.system_ids.[N]
    array<string>    system_id枚举值。
    
    取值如下：
    * HLS：FairPlay
    * DASH：Widevine、PlayReady
    * MSS：PlayReady
  channels.[N].endpoints.[N].dash_package.[N].encryption.url
    string    获取密钥的DRM地址
  channels.[N].endpoints.[N].dash_package.[N].encryption.speke_version
    string    drm speke 版本号 当前只支持1.0
  channels.[N].endpoints.[N].dash_package.[N].encryption.request_mode
    string    请求模式。
    
    取值如下：
    * direct_http：HTTP(S)直接访问DRM。
    * functiongraph_proxy：FunctionGraph代理访问DRM。
  channels.[N].endpoints.[N].dash_package.[N].encryption.http_headers.[N].key
    string    请求头中key字段名
  channels.[N].endpoints.[N].dash_package.[N].encryption.http_headers.[N].value
    string    请求头中key对应的value值
  channels.[N].endpoints.[N].dash_package.[N].encryption.urn
    string    functiongraph_proxy请求模式需要提供functiongraph的urn。
  channels.[N].endpoints.[N].dash_package.[N].ads
    object    广告配置
  channels.[N].endpoints.[N].dash_package.[N].ext_args
    object    其他额外参数
  channels.[N].endpoints.[N].dash_package.[N].request_args.record.[N].start_time
    string    开始时间
  channels.[N].endpoints.[N].dash_package.[N].request_args.record.[N].end_time
    string    结束时间
  channels.[N].endpoints.[N].dash_package.[N].request_args.record.[N].format
    string    格式
  channels.[N].endpoints.[N].dash_package.[N].request_args.record.[N].unit
    string    单位
  channels.[N].endpoints.[N].dash_package.[N].request_args.timeshift.[N].back_time
    string    时移时长字段名
  channels.[N].endpoints.[N].dash_package.[N].request_args.timeshift.[N].unit
    string    单位
  channels.[N].endpoints.[N].dash_package.[N].request_args.live.[N].delay
    string    时延字段
  channels.[N].endpoints.[N].dash_package.[N].request_args.live.[N].unit
    string    单位
  channels.[N].endpoints.[N].dash_package.[N].ad_marker
    string    广告标识。DASH取值："xml+bin"
  channels.[N].endpoints.[N].dash_package.[N].suggested_presentation_delay
    integer    建议播放延迟。单位：秒。取值范围：[1 - 120]
  channels.[N].endpoints.[N].dash_package.[N].minimum_update_period
    integer    索引最短更新周期。单位：秒。取值范围：[1 - 120]
  channels.[N].endpoints.[N].dash_package.[N].min_buffer_time
    integer    最小缓冲时间。单位：秒。取值范围：[1 - 120]
  channels.[N].endpoints.[N].dash_package.[N].enable_access
    boolean    当频道mode是ONLY_OS类型时，允许本输出可以直接从源站拉流，默认：false
    true：允许output访问
    false：禁止output访问
  channels.[N].endpoints.[N].dash_package.[N].allow_all_ip_access
    boolean    是否放通所有的IP访问，默认：false
    true：允许所有的IP地址访问，ip_whitelist配置不生效
    false：不允许所有的IP地址访问，ip_whitelist生效，仅在ip_whitelist配置的ip地址才能访问
  channels.[N].endpoints.[N].dash_package.[N].ip_whitelist
    string    当频道类型mode是ONLY_OS类型时，允许直接从源站拉流的IP白名单
  channels.[N].endpoints.[N].dash_package.[N].cdn_identifier_header.key
    string    请求头中key字段名
  channels.[N].endpoints.[N].dash_package.[N].cdn_identifier_header.value
    string    请求头中key对应的value值
  channels.[N].endpoints.[N].dash_package.[N].origin_domain_master
    string    源站分发域名-主region
    跟CreateOttChannelInfoReq.region一致
    满足正则：^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    最大长度255
  channels.[N].endpoints.[N].dash_package.[N].origin_domain_slave
    string    源站分发域名-备region
    满足正则：^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    最大长度255
  channels.[N].endpoints.[N].dash_package.[N].manifest_name
    string    output的索引文件名字
    默认：index
    长度：0-128
    字符集：大小写字母、数字、"-"、"."、"_"，不能有/路径
  channels.[N].endpoints.[N].dash_package.[N].slave_url
    string    客户自定义的拉流地址，包括方法、域名、路径
  channels.[N].endpoints.[N].dash_package.[N].manifest_selection.stream_order
    string    **参数解释**：
    流排序模式
    **约束限制**：
    不涉及
    **取值范围**：
    - ORIGINAL：保持原始顺序，即按照频道配置中转码模板的顺序
    - VIDEO_BITRATE_ASCENDING：按照视频码率升序
    - VIDEO_BITRATE_DESCENDING：按照视频码率降序
  channels.[N].endpoints.[N].dash_package.[N].manifest_selection.min_video_bandwidth
    integer    **参数解释**：
    视频码率过滤的最小码率
    **约束限制**：
    单位：bit/s；取值必须比max_video_bandwidth小
  channels.[N].endpoints.[N].dash_package.[N].manifest_selection.max_video_bandwidth
    integer    **参数解释**：
    视频码率过滤的最大码率
    **约束限制**：
    单位：bit/s；取值必须比min_video_bandwidth大
  channels.[N].endpoints.[N].mss_package.[N].id
    string    package唯一标识id，由服务创建并在查询时返回，修改endpoints时需要携带。
  channels.[N].endpoints.[N].mss_package.[N].url
    string    客户自定义的拉流地址，包括方法、域名、路径
  channels.[N].endpoints.[N].mss_package.[N].stream_selection.[N].key
    string    拉流URL中用于码率过滤的参数
  channels.[N].endpoints.[N].mss_package.[N].stream_selection.[N].max_bandwidth
    integer    最大码率，单位：bps
    
    取值范围：0 - 104,857,600（100Mbps）
  channels.[N].endpoints.[N].mss_package.[N].stream_selection.[N].min_bandwidth
    integer    最小码率，单位：bps
    
    取值范围：0 - 104,857,600（100Mbps）
  channels.[N].endpoints.[N].mss_package.[N].segment_duration_seconds
    integer    频道输出分片的时长，为必选项
    
    单位：秒。取值范围：1-10
    > 修改分片时长会影响已录制内容的时移和回看服务，请谨慎修改！
  channels.[N].endpoints.[N].mss_package.[N].playlist_window_seconds
    integer    频道直播返回分片的窗口长度，为频道输出分片的时长乘以数量后得到的值。实际返回的分片数不小于3个。
    
    单位：秒。取值范围：0 - 86400（24小时转化成秒后的取值）
  channels.[N].endpoints.[N].mss_package.[N].encryption.key_rotation_interval_seconds
    integer    密钥缓存时间。如果密钥不变，默认缓存七天。
    
    请注意：目前为保留字段，不支持配置。
  channels.[N].endpoints.[N].mss_package.[N].encryption.encryption_method
    string    加密方式。
    
    请注意：目前为保留字段，不支持配置。
  channels.[N].endpoints.[N].mss_package.[N].encryption.level
    string    取值如下：
    - content：一个频道对应一个密钥
    - profile：一个码率对应一个密钥
    
    默认值：content
  channels.[N].endpoints.[N].mss_package.[N].encryption.resource_id
    string    客户生成的DRM内容ID
  channels.[N].endpoints.[N].mss_package.[N].encryption.system_ids.[N]
    array<string>    system_id枚举值。
    
    取值如下：
    * HLS：FairPlay
    * DASH：Widevine、PlayReady
    * MSS：PlayReady
  channels.[N].endpoints.[N].mss_package.[N].encryption.url
    string    获取密钥的DRM地址
  channels.[N].endpoints.[N].mss_package.[N].encryption.speke_version
    string    drm speke 版本号 当前只支持1.0
  channels.[N].endpoints.[N].mss_package.[N].encryption.request_mode
    string    请求模式。
    
    取值如下：
    * direct_http：HTTP(S)直接访问DRM。
    * functiongraph_proxy：FunctionGraph代理访问DRM。
  channels.[N].endpoints.[N].mss_package.[N].encryption.http_headers.[N].key
    string    请求头中key字段名
  channels.[N].endpoints.[N].mss_package.[N].encryption.http_headers.[N].value
    string    请求头中key对应的value值
  channels.[N].endpoints.[N].mss_package.[N].encryption.urn
    string    functiongraph_proxy请求模式需要提供functiongraph的urn。
  channels.[N].endpoints.[N].mss_package.[N].ext_args
    object    其他额外参数
  channels.[N].endpoints.[N].mss_package.[N].delay_segment
    integer    延播时长，单位秒
  channels.[N].endpoints.[N].mss_package.[N].request_args.record.[N].start_time
    string    开始时间
  channels.[N].endpoints.[N].mss_package.[N].request_args.record.[N].end_time
    string    结束时间
  channels.[N].endpoints.[N].mss_package.[N].request_args.record.[N].format
    string    格式
  channels.[N].endpoints.[N].mss_package.[N].request_args.record.[N].unit
    string    单位
  channels.[N].endpoints.[N].mss_package.[N].request_args.timeshift.[N].back_time
    string    时移时长字段名
  channels.[N].endpoints.[N].mss_package.[N].request_args.timeshift.[N].unit
    string    单位
  channels.[N].endpoints.[N].mss_package.[N].request_args.live.[N].delay
    string    时延字段
  channels.[N].endpoints.[N].mss_package.[N].request_args.live.[N].unit
    string    单位
  channels.[N].endpoints.[N].mss_package.[N].enable_access
    boolean    当频道mode是ONLY_OS类型时，允许本输出可以直接从源站拉流，默认：false
    true：允许output访问
    false：禁止output访问
  channels.[N].endpoints.[N].mss_package.[N].allow_all_ip_access
    boolean    是否放通所有的IP访问，默认：false
    true：允许所有的IP地址访问，ip_whitelist配置不生效
    false：不允许所有的IP地址访问，ip_whitelist生效，仅在ip_whitelist配置的ip地址才能访问
  channels.[N].endpoints.[N].mss_package.[N].ip_whitelist
    string    当频道类型mode是ONLY_OS类型时，允许直接从源站拉流的IP白名单
  channels.[N].endpoints.[N].mss_package.[N].cdn_identifier_header.key
    string    请求头中key字段名
  channels.[N].endpoints.[N].mss_package.[N].cdn_identifier_header.value
    string    请求头中key对应的value值
  channels.[N].endpoints.[N].mss_package.[N].origin_domain_master
    string    源站分发域名-主region
    跟CreateOttChannelInfoReq.region一致
    满足正则：^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    最大长度255
  channels.[N].endpoints.[N].mss_package.[N].origin_domain_slave
    string    源站分发域名-备region
    满足正则：^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    最大长度255
  channels.[N].endpoints.[N].mss_package.[N].manifest_name
    string    output的索引文件名字
    默认：index
    长度：0-128
    字符集：大小写字母、数字、"-"、"."、"_"，不能有/路径
  channels.[N].endpoints.[N].mss_package.[N].slave_url
    string    客户自定义的拉流地址，包括方法、域名、路径
  channels.[N].endpoints.[N].mss_package.[N].manifest_selection.stream_order
    string    **参数解释**：
    流排序模式
    **约束限制**：
    不涉及
    **取值范围**：
    - ORIGINAL：保持原始顺序，即按照频道配置中转码模板的顺序
    - VIDEO_BITRATE_ASCENDING：按照视频码率升序
    - VIDEO_BITRATE_DESCENDING：按照视频码率降序
  channels.[N].endpoints.[N].mss_package.[N].manifest_selection.min_video_bandwidth
    integer    **参数解释**：
    视频码率过滤的最小码率
    **约束限制**：
    单位：bit/s；取值必须比max_video_bandwidth小
  channels.[N].endpoints.[N].mss_package.[N].manifest_selection.max_video_bandwidth
    integer    **参数解释**：
    视频码率过滤的最大码率
    **约束限制**：
    单位：bit/s；取值必须比min_video_bandwidth大
  channels.[N].encoder_settings_expand.audio_descriptions.[N].name
    string    音频输出配置的名称。仅支持大小写字母，数字，中划线（-），下划线（_）。
    
    同一个频道不同的音频输出配置名称，不允许重复。
  channels.[N].encoder_settings_expand.audio_descriptions.[N].audio_selector_name
    string    音频选择器名称
  channels.[N].encoder_settings_expand.audio_descriptions.[N].language_code_control
    string    语言代码控制。这里的设置不会修改音频实际的语言，只会修改音频对外展示的语言。
    
    包含如下选项：
    - FOLLOW_INPUT：如果所选音频选择器对应的输出音频有语言，则与其保持一致，否则会以这里配置的语言代码和流名称进行兜底。推荐当前选项，为默认值。
    - USE_CONFIGURED：用户根据实际情况自定义输出音频的语言和流名称。
  channels.[N].encoder_settings_expand.audio_descriptions.[N].language_code
    string    语言代码，输入2或3个小写字母。
  channels.[N].encoder_settings_expand.audio_descriptions.[N].stream_name
    string    流名称
  channels.[N].encoder_settings_expand.video_descriptions.gop_duration_seconds
    integer    自定义gop时长，单位秒，有效取值[0,10]. 默认值0，表示跟随源流，不支持7和9，值无效时按默认值处理
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "channels": [
    {
      "app_name": "ott",
      "domain": "push.testott.hls.com",
      "endpoints": [
        {
          "dash_package": [
            {
              "playlist_window_seconds": 3600,
              "request_args": {
                "live": null,
                "record": [
                  {
                    "end_time": "end",
                    "format": "timestamp",
                    "start_time": "begin",
                    "unit": "second"
                  }
                ],
                "timeshift": [
                  {
                    "back_time": "begin",
                    "unit": "second"
                  }
                ]
              },
              "segment_duration_seconds": 4,
              "stream_selection": [
                {
                  "key": "bitrate=900000-1800000",
                  "max_bandwidth": 1800000,
                  "min_bandwidth": 900000
                }
              ],
              "url": "pull.testott.hls.com/ott/test/index.mpd"
            }
          ],
          "hls_package": [
            {
              "hls_version": "1",
              "playlist_window_seconds": 3600,
              "request_args": {
                "live": null,
                "record": [
                  {
                    "end_time": "end",
                    "format": "timestamp",
                    "start_time": "begin",
                    "unit": "second"
                  }
                ],
                "timeshift": [
                  {
                    "back_time": "begin",
                    "unit": "second"
                  }
                ]
              },
              "segment_duration_seconds": 4,
              "stream_selection": [
                {
                  "key": "sss",
                  "max_bandwidth": 0,
                  "min_bandwidth": 0
                }
              ],
              "url": "pull.testott.hls.com/ott/test/index.m3u8"
            }
          ],
          "mss_package": [
            {
              "playlist_window_seconds": 3600,
              "request_args": {
                "live": null,
                "record": [
                  {
                    "end_time": "end",
                    "format": "timestamp",
                    "start_time": "begin",
                    "unit": "second"
                  }
                ],
                "timeshift": [
                  {
                    "back_time": "begin",
                    "unit": "second"
                  }
                ]
              },
              "segment_duration_seconds": 4,
              "stream_selection": [
                {
                  "key": "bitrate=900000-1800000",
                  "max_bandwidth": 1800000,
                  "min_bandwidth": 900000
                }
              ],
              "url": "pull.testott.hls.com/ott/channel/manifest"
            }
          ]
        }
      ],
      "id": "test",
      "input": {
        "failover_conditions": {
          "input_loss_threshold_msec": 100,
          "input_preference": "EQUAL"
        },
        "input_protocol": "RTMP_PUSH",
        "sources": [
          {
            "bitrate": 1024,
            "height": 100,
            "url": "rtmp://push.testott.hls.com/ott/test_1024?request_source=ott\u0026channel_id=test",
            "width": 100
          }
        ]
      },
      "name": "testname",
      "record_settings": {
        "rollingbuffer_duration": 86400
      },
      "state": "OFF"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "app_name": "ott",
  "domain": "push.testott.hls.com",
  "id": "agbc",
  "result_code": "LIVE.103011019",
  "result_msg": "The resource to access is not exists"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
