# ModifyOttChannelInfoEndPoints

修改频道打包信息。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/ott/channels/endpoints`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --app_name
    required    string    body    组名或应用名
  --domain
    required    string    body    频道推流域名
  --id
    required    string    body    频道ID。频道唯一标识，为必填项
  --endpoints.[N].dash_package.[N].ad_marker
    optional    string    body    广告标识。DASH取值："xml+bin"
  --endpoints.[N].dash_package.[N].ads
    optional    object    body    广告配置
  --endpoints.[N].dash_package.[N].allow_all_ip_access
    optional    boolean    body    是否放通所有的IP访问，默认：false
    true：允许所有的IP地址访问，ip_whitelist配置不生效
    false：不允许所有的IP地址访问，ip_whitelist生效，仅在ip_whitelist配置的ip地址才能访问
  --endpoints.[N].dash_package.[N].cdn_identifier_header.key
    optional    string    body    请求头中key字段名
  --endpoints.[N].dash_package.[N].cdn_identifier_header.value
    optional    string    body    请求头中key对应的value值
  --endpoints.[N].dash_package.[N].enable_access
    optional    boolean    body    当频道mode是ONLY_OS类型时，允许本输出可以直接从源站拉流，默认：false
    true：允许output访问
    false：禁止output访问
  --endpoints.[N].dash_package.[N].encryption.encryption_method
    optional    string    body    加密方式。
    
    请注意：目前为保留字段，不支持配置。
  --endpoints.[N].dash_package.[N].encryption.http_headers.[N].key
    optional    string    body    请求头中key字段名
  --endpoints.[N].dash_package.[N].encryption.http_headers.[N].value
    optional    string    body    请求头中key对应的value值
  --endpoints.[N].dash_package.[N].encryption.key_rotation_interval_seconds
    optional    integer    body    密钥缓存时间。如果密钥不变，默认缓存七天。
    
    请注意：目前为保留字段，不支持配置。
  --endpoints.[N].dash_package.[N].encryption.level
    optional    string    body    取值如下：
    - content：一个频道对应一个密钥
    - profile：一个码率对应一个密钥
    
    默认值：content
  --endpoints.[N].dash_package.[N].encryption.request_mode
    optional    string    body    请求模式。
    
    取值如下：
    * direct_http：HTTP(S)直接访问DRM。
    * functiongraph_proxy：FunctionGraph代理访问DRM。
  --endpoints.[N].dash_package.[N].encryption.resource_id
    optional    string    body    客户生成的DRM内容ID
  --endpoints.[N].dash_package.[N].encryption.speke_version
    optional    string    body    drm speke 版本号 当前只支持1.0
  --endpoints.[N].dash_package.[N].encryption.system_ids.[N]
    optional    array<string>    body    system_id枚举值。
    
    取值如下：
    * HLS：FairPlay
    * DASH：Widevine、PlayReady
    * MSS：PlayReady
  --endpoints.[N].dash_package.[N].encryption.url
    optional    string    body    获取密钥的DRM地址
  --endpoints.[N].dash_package.[N].encryption.urn
    optional    string    body    functiongraph_proxy请求模式需要提供functiongraph的urn。
  --endpoints.[N].dash_package.[N].ext_args
    optional    object    body    其他额外参数
  --endpoints.[N].dash_package.[N].id
    optional    string    body    package唯一标识id，由服务创建并在查询时返回，修改endpoints时需要携带。
  --endpoints.[N].dash_package.[N].ip_whitelist
    optional    string    body    当频道类型mode是ONLY_OS类型时，允许直接从源站拉流的IP白名单
  --endpoints.[N].dash_package.[N].manifest_name
    optional    string    body    output的索引文件名字
    默认：index
    长度：0-128
    字符集：大小写字母、数字、"-"、"."、"_"，不能有/路径
  --endpoints.[N].dash_package.[N].manifest_selection.max_video_bandwidth
    optional    integer    body    **参数解释**：
    视频码率过滤的最大码率
    **约束限制**：
    单位：bit/s；取值必须比min_video_bandwidth大
  --endpoints.[N].dash_package.[N].manifest_selection.min_video_bandwidth
    optional    integer    body    **参数解释**：
    视频码率过滤的最小码率
    **约束限制**：
    单位：bit/s；取值必须比max_video_bandwidth小
  --endpoints.[N].dash_package.[N].manifest_selection.stream_order
    optional    string    body    **参数解释**：
    流排序模式
    **约束限制**：
    不涉及
    **取值范围**：
    - ORIGINAL：保持原始顺序，即按照频道配置中转码模板的顺序
    - VIDEO_BITRATE_ASCENDING：按照视频码率升序
    - VIDEO_BITRATE_DESCENDING：按照视频码率降序
  --endpoints.[N].dash_package.[N].min_buffer_time
    optional    integer    body    最小缓冲时间。单位：秒。取值范围：[1 - 120]
  --endpoints.[N].dash_package.[N].minimum_update_period
    optional    integer    body    索引最短更新周期。单位：秒。取值范围：[1 - 120]
  --endpoints.[N].dash_package.[N].origin_domain_master
    optional    string    body    源站分发域名-主region
    跟CreateOttChannelInfoReq.region一致
    满足正则：^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    最大长度255
  --endpoints.[N].dash_package.[N].origin_domain_slave
    optional    string    body    源站分发域名-备region
    满足正则：^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    最大长度255
  --endpoints.[N].dash_package.[N].playlist_window_seconds
    optional    integer    body    频道直播返回分片的窗口长度，为频道输出分片的时长乘以数量后得到的值。实际返回的分片数不小于3个。
    
    单位：秒。取值范围：0 - 86400（24小时转化成秒后的取值）
  --endpoints.[N].dash_package.[N].request_args.live.[N].delay
    optional    string    body    时延字段
  --endpoints.[N].dash_package.[N].request_args.live.[N].unit
    optional    string    body    单位
  --endpoints.[N].dash_package.[N].request_args.record.[N].end_time
    optional    string    body    结束时间
  --endpoints.[N].dash_package.[N].request_args.record.[N].format
    optional    string    body    格式
  --endpoints.[N].dash_package.[N].request_args.record.[N].start_time
    optional    string    body    开始时间
  --endpoints.[N].dash_package.[N].request_args.record.[N].unit
    optional    string    body    单位
  --endpoints.[N].dash_package.[N].request_args.timeshift.[N].back_time
    optional    string    body    时移时长字段名
  --endpoints.[N].dash_package.[N].request_args.timeshift.[N].unit
    optional    string    body    单位
  --endpoints.[N].dash_package.[N].segment_duration_seconds
    optional    integer    body    频道输出分片的时长，为必选项
    
    单位：秒。取值范围：1-10
    > 修改分片时长会影响已录制内容的时移和回看服务，请谨慎修改！
  --endpoints.[N].dash_package.[N].slave_url
    optional    string    body    客户自定义的拉流地址，包括方法、域名、路径
  --endpoints.[N].dash_package.[N].stream_selection.[N].key
    optional    string    body    拉流URL中用于码率过滤的参数
  --endpoints.[N].dash_package.[N].stream_selection.[N].max_bandwidth
    optional    integer    body    最大码率，单位：bps
    
    取值范围：0 - 104,857,600（100Mbps）
  --endpoints.[N].dash_package.[N].stream_selection.[N].min_bandwidth
    optional    integer    body    最小码率，单位：bps
    
    取值范围：0 - 104,857,600（100Mbps）
  --endpoints.[N].dash_package.[N].suggested_presentation_delay
    optional    integer    body    建议播放延迟。单位：秒。取值范围：[1 - 120]
  --endpoints.[N].dash_package.[N].url
    optional    string    body    客户自定义的拉流地址，包括方法、域名、路径
  --endpoints.[N].hls_package.[N].ad_marker.[N]
    optional    array<string>    body    广告标识。
    
    HLS取值：["ENHANCED_SCTE35"]。
  --endpoints.[N].hls_package.[N].ads
    optional    object    body    广告配置
  --endpoints.[N].hls_package.[N].allow_all_ip_access
    optional    boolean    body    是否放通所有的IP访问，默认：false
    true：允许所有的IP地址访问，ip_whitelist配置不生效
    false：不允许所有的IP地址访问，ip_whitelist生效，仅在ip_whitelist配置的ip地址才能访问
  --endpoints.[N].hls_package.[N].cdn_identifier_header.key
    optional    string    body    请求头中key字段名
  --endpoints.[N].hls_package.[N].cdn_identifier_header.value
    optional    string    body    请求头中key对应的value值
  --endpoints.[N].hls_package.[N].enable_access
    optional    boolean    body    当频道mode是ONLY_OS类型时，允许本输出可以直接从源站拉流，默认：false
    true：允许output访问
    false：禁止output访问
  --endpoints.[N].hls_package.[N].encryption.encryption_method
    optional    string    body    加密方式。
    
    请注意：目前为保留字段，不支持配置。
  --endpoints.[N].hls_package.[N].encryption.http_headers.[N].key
    optional    string    body    请求头中key字段名
  --endpoints.[N].hls_package.[N].encryption.http_headers.[N].value
    optional    string    body    请求头中key对应的value值
  --endpoints.[N].hls_package.[N].encryption.key_rotation_interval_seconds
    optional    integer    body    密钥缓存时间。如果密钥不变，默认缓存七天。
    
    请注意：目前为保留字段，不支持配置。
  --endpoints.[N].hls_package.[N].encryption.level
    optional    string    body    取值如下：
    - content：一个频道对应一个密钥
    - profile：一个码率对应一个密钥
    
    默认值：content
  --endpoints.[N].hls_package.[N].encryption.request_mode
    optional    string    body    请求模式。
    
    取值如下：
    * direct_http：HTTP(S)直接访问DRM。
    * functiongraph_proxy：FunctionGraph代理访问DRM。
  --endpoints.[N].hls_package.[N].encryption.resource_id
    optional    string    body    客户生成的DRM内容ID
  --endpoints.[N].hls_package.[N].encryption.speke_version
    optional    string    body    drm speke 版本号 当前只支持1.0
  --endpoints.[N].hls_package.[N].encryption.system_ids.[N]
    optional    array<string>    body    system_id枚举值。
    
    取值如下：
    * HLS：FairPlay
    * DASH：Widevine、PlayReady
    * MSS：PlayReady
  --endpoints.[N].hls_package.[N].encryption.url
    optional    string    body    获取密钥的DRM地址
  --endpoints.[N].hls_package.[N].encryption.urn
    optional    string    body    functiongraph_proxy请求模式需要提供functiongraph的urn。
  --endpoints.[N].hls_package.[N].ext_args
    optional    object    body    其他额外参数
  --endpoints.[N].hls_package.[N].hls_version
    optional    string    body    HLS版本号
  --endpoints.[N].hls_package.[N].id
    optional    string    body    package唯一标识id，由服务创建并在查询时返回，修改endpoints时需要携带。
  --endpoints.[N].hls_package.[N].ip_whitelist
    optional    string    body    当频道类型mode是ONLY_OS类型时，允许直接从源站拉流的IP白名单
  --endpoints.[N].hls_package.[N].manifest_name
    optional    string    body    output的索引文件名字
    默认：index
    长度：0-128
    字符集：大小写字母、数字、"-"、"."、"_"，不能有/路径
  --endpoints.[N].hls_package.[N].manifest_selection.max_video_bandwidth
    optional    integer    body    **参数解释**：
    视频码率过滤的最大码率
    **约束限制**：
    单位：bit/s；取值必须比min_video_bandwidth大
  --endpoints.[N].hls_package.[N].manifest_selection.min_video_bandwidth
    optional    integer    body    **参数解释**：
    视频码率过滤的最小码率
    **约束限制**：
    单位：bit/s；取值必须比max_video_bandwidth小
  --endpoints.[N].hls_package.[N].manifest_selection.stream_order
    optional    string    body    **参数解释**：
    流排序模式
    **约束限制**：
    不涉及
    **取值范围**：
    - ORIGINAL：保持原始顺序，即按照频道配置中转码模板的顺序
    - VIDEO_BITRATE_ASCENDING：按照视频码率升序
    - VIDEO_BITRATE_DESCENDING：按照视频码率降序
  --endpoints.[N].hls_package.[N].origin_domain_master
    optional    string    body    源站分发域名-主region
    跟CreateOttChannelInfoReq.region一致
    满足正则：^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    最大长度255
  --endpoints.[N].hls_package.[N].origin_domain_slave
    optional    string    body    源站分发域名-备region
    满足正则：^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    最大长度255
  --endpoints.[N].hls_package.[N].playlist_window_seconds
    optional    integer    body    频道直播返回分片的窗口长度，为频道输出分片的时长乘以数量后得到的值。实际返回的分片数不小于3个。
    
    单位：秒。取值范围：0 - 86400（24小时转化成秒后的取值）
  --endpoints.[N].hls_package.[N].request_args.live.[N].delay
    optional    string    body    时延字段
  --endpoints.[N].hls_package.[N].request_args.live.[N].unit
    optional    string    body    单位
  --endpoints.[N].hls_package.[N].request_args.record.[N].end_time
    optional    string    body    结束时间
  --endpoints.[N].hls_package.[N].request_args.record.[N].format
    optional    string    body    格式
  --endpoints.[N].hls_package.[N].request_args.record.[N].start_time
    optional    string    body    开始时间
  --endpoints.[N].hls_package.[N].request_args.record.[N].unit
    optional    string    body    单位
  --endpoints.[N].hls_package.[N].request_args.timeshift.[N].back_time
    optional    string    body    时移时长字段名
  --endpoints.[N].hls_package.[N].request_args.timeshift.[N].unit
    optional    string    body    单位
  --endpoints.[N].hls_package.[N].segment_duration_seconds
    optional    integer    body    频道输出分片的时长，为必选项
    
    单位：秒。取值范围：1-10
    > 修改分片时长会影响已录制内容的时移和回看服务，请谨慎修改！
  --endpoints.[N].hls_package.[N].slave_url
    optional    string    body    客户自定义的拉流地址，包括方法、域名、路径
  --endpoints.[N].hls_package.[N].stream_selection.[N].key
    optional    string    body    拉流URL中用于码率过滤的参数
  --endpoints.[N].hls_package.[N].stream_selection.[N].max_bandwidth
    optional    integer    body    最大码率，单位：bps
    
    取值范围：0 - 104,857,600（100Mbps）
  --endpoints.[N].hls_package.[N].stream_selection.[N].min_bandwidth
    optional    integer    body    最小码率，单位：bps
    
    取值范围：0 - 104,857,600（100Mbps）
  --endpoints.[N].hls_package.[N].url
    optional    string    body    客户自定义的拉流地址，包括方法、域名、路径
  --endpoints.[N].mss_package.[N].allow_all_ip_access
    optional    boolean    body    是否放通所有的IP访问，默认：false
    true：允许所有的IP地址访问，ip_whitelist配置不生效
    false：不允许所有的IP地址访问，ip_whitelist生效，仅在ip_whitelist配置的ip地址才能访问
  --endpoints.[N].mss_package.[N].cdn_identifier_header.key
    optional    string    body    请求头中key字段名
  --endpoints.[N].mss_package.[N].cdn_identifier_header.value
    optional    string    body    请求头中key对应的value值
  --endpoints.[N].mss_package.[N].delay_segment
    optional    integer    body    延播时长，单位秒
  --endpoints.[N].mss_package.[N].enable_access
    optional    boolean    body    当频道mode是ONLY_OS类型时，允许本输出可以直接从源站拉流，默认：false
    true：允许output访问
    false：禁止output访问
  --endpoints.[N].mss_package.[N].encryption.encryption_method
    optional    string    body    加密方式。
    
    请注意：目前为保留字段，不支持配置。
  --endpoints.[N].mss_package.[N].encryption.http_headers.[N].key
    optional    string    body    请求头中key字段名
  --endpoints.[N].mss_package.[N].encryption.http_headers.[N].value
    optional    string    body    请求头中key对应的value值
  --endpoints.[N].mss_package.[N].encryption.key_rotation_interval_seconds
    optional    integer    body    密钥缓存时间。如果密钥不变，默认缓存七天。
    
    请注意：目前为保留字段，不支持配置。
  --endpoints.[N].mss_package.[N].encryption.level
    optional    string    body    取值如下：
    - content：一个频道对应一个密钥
    - profile：一个码率对应一个密钥
    
    默认值：content
  --endpoints.[N].mss_package.[N].encryption.request_mode
    optional    string    body    请求模式。
    
    取值如下：
    * direct_http：HTTP(S)直接访问DRM。
    * functiongraph_proxy：FunctionGraph代理访问DRM。
  --endpoints.[N].mss_package.[N].encryption.resource_id
    optional    string    body    客户生成的DRM内容ID
  --endpoints.[N].mss_package.[N].encryption.speke_version
    optional    string    body    drm speke 版本号 当前只支持1.0
  --endpoints.[N].mss_package.[N].encryption.system_ids.[N]
    optional    array<string>    body    system_id枚举值。
    
    取值如下：
    * HLS：FairPlay
    * DASH：Widevine、PlayReady
    * MSS：PlayReady
  --endpoints.[N].mss_package.[N].encryption.url
    optional    string    body    获取密钥的DRM地址
  --endpoints.[N].mss_package.[N].encryption.urn
    optional    string    body    functiongraph_proxy请求模式需要提供functiongraph的urn。
  --endpoints.[N].mss_package.[N].ext_args
    optional    object    body    其他额外参数
  --endpoints.[N].mss_package.[N].id
    optional    string    body    package唯一标识id，由服务创建并在查询时返回，修改endpoints时需要携带。
  --endpoints.[N].mss_package.[N].ip_whitelist
    optional    string    body    当频道类型mode是ONLY_OS类型时，允许直接从源站拉流的IP白名单
  --endpoints.[N].mss_package.[N].manifest_name
    optional    string    body    output的索引文件名字
    默认：index
    长度：0-128
    字符集：大小写字母、数字、"-"、"."、"_"，不能有/路径
  --endpoints.[N].mss_package.[N].manifest_selection.max_video_bandwidth
    optional    integer    body    **参数解释**：
    视频码率过滤的最大码率
    **约束限制**：
    单位：bit/s；取值必须比min_video_bandwidth大
  --endpoints.[N].mss_package.[N].manifest_selection.min_video_bandwidth
    optional    integer    body    **参数解释**：
    视频码率过滤的最小码率
    **约束限制**：
    单位：bit/s；取值必须比max_video_bandwidth小
  --endpoints.[N].mss_package.[N].manifest_selection.stream_order
    optional    string    body    **参数解释**：
    流排序模式
    **约束限制**：
    不涉及
    **取值范围**：
    - ORIGINAL：保持原始顺序，即按照频道配置中转码模板的顺序
    - VIDEO_BITRATE_ASCENDING：按照视频码率升序
    - VIDEO_BITRATE_DESCENDING：按照视频码率降序
  --endpoints.[N].mss_package.[N].origin_domain_master
    optional    string    body    源站分发域名-主region
    跟CreateOttChannelInfoReq.region一致
    满足正则：^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    最大长度255
  --endpoints.[N].mss_package.[N].origin_domain_slave
    optional    string    body    源站分发域名-备region
    满足正则：^(\[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.){2,}[a-zA-Z]{2,16}$
    最大长度255
  --endpoints.[N].mss_package.[N].playlist_window_seconds
    optional    integer    body    频道直播返回分片的窗口长度，为频道输出分片的时长乘以数量后得到的值。实际返回的分片数不小于3个。
    
    单位：秒。取值范围：0 - 86400（24小时转化成秒后的取值）
  --endpoints.[N].mss_package.[N].request_args.live.[N].delay
    optional    string    body    时延字段
  --endpoints.[N].mss_package.[N].request_args.live.[N].unit
    optional    string    body    单位
  --endpoints.[N].mss_package.[N].request_args.record.[N].end_time
    optional    string    body    结束时间
  --endpoints.[N].mss_package.[N].request_args.record.[N].format
    optional    string    body    格式
  --endpoints.[N].mss_package.[N].request_args.record.[N].start_time
    optional    string    body    开始时间
  --endpoints.[N].mss_package.[N].request_args.record.[N].unit
    optional    string    body    单位
  --endpoints.[N].mss_package.[N].request_args.timeshift.[N].back_time
    optional    string    body    时移时长字段名
  --endpoints.[N].mss_package.[N].request_args.timeshift.[N].unit
    optional    string    body    单位
  --endpoints.[N].mss_package.[N].segment_duration_seconds
    optional    integer    body    频道输出分片的时长，为必选项
    
    单位：秒。取值范围：1-10
    > 修改分片时长会影响已录制内容的时移和回看服务，请谨慎修改！
  --endpoints.[N].mss_package.[N].slave_url
    optional    string    body    客户自定义的拉流地址，包括方法、域名、路径
  --endpoints.[N].mss_package.[N].stream_selection.[N].key
    optional    string    body    拉流URL中用于码率过滤的参数
  --endpoints.[N].mss_package.[N].stream_selection.[N].max_bandwidth
    optional    integer    body    最大码率，单位：bps
    
    取值范围：0 - 104,857,600（100Mbps）
  --endpoints.[N].mss_package.[N].stream_selection.[N].min_bandwidth
    optional    integer    body    最小码率，单位：bps
    
    取值范围：0 - 104,857,600（100Mbps）
  --endpoints.[N].mss_package.[N].url
    optional    string    body    客户自定义的拉流地址，包括方法、域名、路径
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live ModifyOttChannelInfoEndPoints/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ModifyOttChannelInfoEndPoints/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_name": "live",
    "domain": "www.huaweiott.pushdomain.com",
    "endpoints": [
      {
        "dash_package": [
          {
            "ad_marker": "xml+bin",
            "ads": {},
            "allow_all_ip_access": true,
            "cdn_identifier_header": {
              "key": "string",
              "value": "string"
            },
            "enable_access": true,
            "encryption": {
              "encryption_method": "SAMPLE-AES",
              "http_headers": [
                {
                  "key": "string",
                  "value": "string"
                }
              ],
              "key_rotation_interval_seconds": 0,
              "level": "content",
              "request_mode": "direct_http",
              "resource_id": "string",
              "speke_version": 1,
              "system_ids": [
                {}
              ],
              "url": "string",
              "urn": "string"
            },
            "ext_args": {},
            "id": "374e48f3ce",
            "ip_whitelist": "string",
            "manifest_name": "string",
            "manifest_selection": {
              "max_video_bandwidth": 0,
              "min_video_bandwidth": 0,
              "stream_order": "ORIGINAL"
            },
            "min_buffer_time": 0,
            "minimum_update_period": 0,
            "origin_domain_master": "string",
            "origin_domain_slave": "string",
            "playlist_window_seconds": 0,
            "request_args": {
              "live": [
                {
                  "delay": "string",
                  "unit": "string"
                }
              ],
              "record": [
                {
                  "end_time": "string",
                  "format": "string",
                  "start_time": "string",
                  "unit": "string"
                }
              ],
              "timeshift": [
                {
                  "back_time": "string",
                  "unit": "string"
                }
              ]
            },
            "segment_duration_seconds": 0,
            "slave_url": "string",
            "stream_selection": [
              {
                "key": "your.pull.domain.com/ott/test.manifest",
                "max_bandwidth": 0,
                "min_bandwidth": 0
              }
            ],
            "suggested_presentation_delay": 0,
            "url": "your.pull.domain.com/ott/test/index.mpd"
          }
        ],
        "hls_package": [
          {
            "ad_marker": [
              {}
            ],
            "ads": {},
            "allow_all_ip_access": true,
            "cdn_identifier_header": {
              "key": "string",
              "value": "string"
            },
            "enable_access": true,
            "encryption": {
              "encryption_method": "SAMPLE-AES",
              "http_headers": [
                {
                  "key": "string",
                  "value": "string"
                }
              ],
              "key_rotation_interval_seconds": 0,
              "level": "content",
              "request_mode": "direct_http",
              "resource_id": "string",
              "speke_version": 1,
              "system_ids": [
                {}
              ],
              "url": "string",
              "urn": "string"
            },
            "ext_args": {},
            "hls_version": "string",
            "id": "374e48f3ce",
            "ip_whitelist": "string",
            "manifest_name": "string",
            "manifest_selection": {
              "max_video_bandwidth": 0,
              "min_video_bandwidth": 0,
              "stream_order": "ORIGINAL"
            },
            "origin_domain_master": "string",
            "origin_domain_slave": "string",
            "playlist_window_seconds": 0,
            "request_args": {
              "live": [
                {
                  "delay": "string",
                  "unit": "string"
                }
              ],
              "record": [
                {
                  "end_time": "string",
                  "format": "string",
                  "start_time": "string",
                  "unit": "string"
                }
              ],
              "timeshift": [
                {
                  "back_time": "string",
                  "unit": "string"
                }
              ]
            },
            "segment_duration_seconds": 0,
            "slave_url": "string",
            "stream_selection": [
              {
                "key": "your.pull.domain.com/ott/test.manifest",
                "max_bandwidth": 0,
                "min_bandwidth": 0
              }
            ],
            "url": "your.pull.domain.com/ott/test/index.m3u8"
          }
        ],
        "mss_package": [
          {
            "allow_all_ip_access": true,
            "cdn_identifier_header": {
              "key": "string",
              "value": "string"
            },
            "delay_segment": 0,
            "enable_access": true,
            "encryption": {
              "encryption_method": "SAMPLE-AES",
              "http_headers": [
                {
                  "key": "string",
                  "value": "string"
                }
              ],
              "key_rotation_interval_seconds": 0,
              "level": "content",
              "request_mode": "direct_http",
              "resource_id": "string",
              "speke_version": 1,
              "system_ids": [
                {}
              ],
              "url": "string",
              "urn": "string"
            },
            "ext_args": {},
            "id": "374e48f3ce",
            "ip_whitelist": "string",
            "manifest_name": "string",
            "manifest_selection": {
              "max_video_bandwidth": 0,
              "min_video_bandwidth": 0,
              "stream_order": "ORIGINAL"
            },
            "origin_domain_master": "string",
            "origin_domain_slave": "string",
            "playlist_window_seconds": 0,
            "request_args": {
              "live": [
                {
                  "delay": "string",
                  "unit": "string"
                }
              ],
              "record": [
                {
                  "end_time": "string",
                  "format": "string",
                  "start_time": "string",
                  "unit": "string"
                }
              ],
              "timeshift": [
                {
                  "back_time": "string",
                  "unit": "string"
                }
              ]
            },
            "segment_duration_seconds": 0,
            "slave_url": "string",
            "stream_selection": [
              {
                "key": "your.pull.domain.com/ott/test.manifest",
                "max_bandwidth": 0,
                "min_bandwidth": 0
              }
            ],
            "url": "your.pull.domain.com/ott/test.manifest"
          }
        ]
      }
    ],
    "id": "channelId"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live ModifyOttChannelInfoEndPoints/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result_code
    string    错误码
  result_msg
    string    错误描述
  domain
    string    推流域名
  app_name
    string    组名或应用名，为必填项
  id
    string    频道ID。频道唯一标识，为必填项
  sources.[N].url
    string    RTMP推流地址
  sources.[N].bitrate
    integer    码率。
    
    单位：bps。取值范围：(0,104,857,600]（100Mbps）
  sources.[N].width
    integer    分辨率对应宽的值。取值范围：0 - 4096（4K）
  sources.[N].height
    integer    分辨率对应高的值。取值范围：0 - 2160（4K）
  sources.[N].enable_snapshot
    boolean    描述是否使用该流做截图
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_name": "ott",
  "domain": "push.testott.hls.com",
  "id": "test",
  "result_code": "LIVE.100000000",
  "result_msg": "SUCCESS"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "app_name": "ott",
  "domain": "push.testott.hls.com",
  "id": "",
  "result_code": "LIVE.100011001",
  "result_msg": "param check failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
