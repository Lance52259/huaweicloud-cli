# ModifyOttChannelInfoInput

修改频道入流信息。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/ott/channels/input`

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
  --encoder_settings_expand.audio_descriptions.[N].audio_selector_name
    optional    string    body    音频选择器名称
  --encoder_settings_expand.audio_descriptions.[N].language_code
    optional    string    body    语言代码，输入2或3个小写字母。
  --encoder_settings_expand.audio_descriptions.[N].language_code_control
    optional    string    body    语言代码控制。这里的设置不会修改音频实际的语言，只会修改音频对外展示的语言。
    
    包含如下选项：
    - FOLLOW_INPUT：如果所选音频选择器对应的输出音频有语言，则与其保持一致，否则会以这里配置的语言代码和流名称进行兜底。推荐当前选项，为默认值。
    - USE_CONFIGURED：用户根据实际情况自定义输出音频的语言和流名称。
  --encoder_settings_expand.audio_descriptions.[N].name
    optional    string    body    音频输出配置的名称。仅支持大小写字母，数字，中划线（-），下划线（_）。
    
    同一个频道不同的音频输出配置名称，不允许重复。
  --encoder_settings_expand.audio_descriptions.[N].stream_name
    optional    string    body    流名称
  --encoder_settings_expand.video_descriptions.gop_duration_seconds
    optional    integer    body    自定义gop时长，单位秒，有效取值[0,10]. 默认值0，表示跟随源流，不支持7和9，值无效时按默认值处理
  --input.ad_triggers.[N]
    optional    array<string>    body    广告触发器配置。
    
    包含如下取值：
    - Splice insert：拼接插入
    - Provider advertisement：提供商广告
    - Distributor advertisement：分销商广告
    - Provider placement opportunity：提供商置放机会
    - Distributor placement opportunity：分销商置放机会
  --input.audio_selectors.[N].name
    optional    string    body    音频选择器的名称。仅支持大小写字母、数字、中划线和下划线。
    
    同一个频道中每个选择器的名称需要唯一。
  --input.audio_selectors.[N].selector_settings.audio_hls_selection.group_id
    optional    string    body    hls音频选择器gid
  --input.audio_selectors.[N].selector_settings.audio_hls_selection.name
    optional    string    body    hls音频选择器名
  --input.audio_selectors.[N].selector_settings.audio_language_selection.language_code
    optional    string    body    语言简称，输入2或3个小写字母的语言代码。
  --input.audio_selectors.[N].selector_settings.audio_language_selection.language_selection_policy
    optional    string    body    语言输出策略。
    
    取值如下：
    - LOOSE：宽松匹配，示例“eng”会优先匹配源流中语言为English的音轨，如果匹配不到，则选择PID最小的音轨。
    - STRICT：严格匹配，示例“eng”会严格匹配源流中语言为English的音轨，如果匹配不到，媒体直播服务会自动补齐一个静音分片，当终端使用此音频选择器播放视频时，会静音播放。
  --input.audio_selectors.[N].selector_settings.audio_pid_selection.pid
    optional    integer    body    设置PID的值
  --input.failover_conditions.input_loss_threshold_msec
    optional    integer    body    入流停止的时长阈值。到达此阈值后，自动触发主备切换。
    
    单位：毫秒，取值范围：0 - 3600000。
    
    非必填，默认填2000ms。
  --input.failover_conditions.input_preference
    optional    string    body    以主入流URL为第一优先级（PRIMARY）或主备URL平等切换（EQUAL）。
    
    如果是平等切换时，使用的是备URL，不会自动切换至主URL。
    
    非必填，默认值为EQUAL。
  --input.input_protocol
    optional    string    body    频道入流协议
    - FLV_PULL
    - RTMP_PUSH
    - HLS_PULL
    - SRT_PULL
    - SRT_PUSH
  --input.ip_port_mode
    optional    boolean    body    当推流协议为SRT_PUSH时，如果配置了直推源站，编码器不支持输入streamid，需要打开设置为true
  --input.ip_whitelist
    optional    string    body    SRT_PUSH类型时，客户push ip白名单
  --input.max_bandwidth_limit
    optional    integer    body    当入流协议为HLS_PULL时，需要配置的最大带宽。
    
    用户提供的拉流URL中，针对不同码率的音视频，均会携带带宽参数“BANDWIDTH”。
    - 如果这里配置最大带宽，媒体直播服务从URL拉流时，会选择小于最大带宽且码率最大的音视频流，推流到源站。
    - 如果这里未配置最大带宽，媒体直播服务从URL拉流时，会默认选择“BANDWIDTH”最高的音视频流，推流到源站。
  --input.scte35_source
    optional    string    body    广告的scte35信号源。
    
    仅HLS_PULL类型的频道支持此配置，且目前仅支持SEGMENTS。
  --input.secondary_sources.[N].backup_urls.[N]
    optional    array<string>    body    备入流地址列表
  --input.secondary_sources.[N].bitrate
    optional    integer    body    码率。无需直播转码时，此参数为必填项
    
    单位：bps。取值范围：(0,104,857,600]（100Mbps）
  --input.secondary_sources.[N].bitrate_for3u8
    optional    boolean    body    是否使用bitrate来固定码率。默认值：false
  --input.secondary_sources.[N].height
    optional    integer    body    分辨率对应高的值，非必填项
    
    取值范围：0 - 2160（4K）
  --input.secondary_sources.[N].latency
    optional    integer    body    频道为SRT_PULL类型时的拉流时延。
  --input.secondary_sources.[N].passphrase
    optional    string    body    协议为SRT_PUSH时的加密信息
  --input.secondary_sources.[N].pbkeylen
    optional    integer    body    srt加密算法
  --input.secondary_sources.[N].stream_id
    optional    string    body    频道为SRT_PULL类型时，拉流地址的Stream ID。
  --input.secondary_sources.[N].url
    optional    string    body    频道源流URL，用于外部拉流
  --input.secondary_sources.[N].width
    optional    integer    body    分辨率对应宽的值，非必填项
    
    取值范围：0 - 4096（4K）
  --input.sources.[N].backup_urls.[N]
    optional    array<string>    body    备入流地址列表
  --input.sources.[N].bitrate
    optional    integer    body    码率。无需直播转码时，此参数为必填项
    
    单位：bps。取值范围：(0,104,857,600]（100Mbps）
  --input.sources.[N].bitrate_for3u8
    optional    boolean    body    是否使用bitrate来固定码率。默认值：false
  --input.sources.[N].enable_snapshot
    optional    boolean    body    描述是否使用该流做截图
  --input.sources.[N].height
    optional    integer    body    分辨率对应高的值，非必填项
    
    取值范围：0 - 2160（4K）
  --input.sources.[N].latency
    optional    integer    body    频道为SRT_PULL类型时的拉流时延。
  --input.sources.[N].passphrase
    optional    string    body    协议为SRT_PUSH时的加密信息
  --input.sources.[N].pbkeylen
    optional    integer    body    srt加密算法
  --input.sources.[N].stream_id
    optional    string    body    频道为SRT_PULL类型时，拉流地址的Stream ID。
  --input.sources.[N].url
    optional    string    body    频道源流URL，用于外部拉流
  --input.sources.[N].width
    optional    integer    body    分辨率对应宽的值，非必填项
    
    取值范围：0 - 4096（4K）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live ModifyOttChannelInfoInput/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ModifyOttChannelInfoInput/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_name": "live",
    "domain": "www.huaweiott.pushdomain.com",
    "encoder_settings_expand": {
      "audio_descriptions": [
        {
          "audio_selector_name": "test",
          "language_code": "cn",
          "language_code_control": "FOLLOW_INPUT",
          "name": "test",
          "stream_name": "Arabic"
        }
      ],
      "video_descriptions": {
        "gop_duration_seconds": 0
      }
    },
    "id": "channelId",
    "input": {
      "ad_triggers": [
        {}
      ],
      "audio_selectors": [
        {
          "name": "string",
          "selector_settings": {
            "audio_hls_selection": {
              "group_id": "string",
              "name": "string"
            },
            "audio_language_selection": {
              "language_code": "string",
              "language_selection_policy": "LOOSE"
            },
            "audio_pid_selection": {
              "pid": 0
            }
          }
        }
      ],
      "failover_conditions": {
        "input_loss_threshold_msec": 0,
        "input_preference": "EQUAL"
      },
      "input_protocol": "FLV_PULL",
      "ip_port_mode": true,
      "ip_whitelist": "string",
      "max_bandwidth_limit": 0,
      "scte35_source": "SEGMENTS,MANIFEST",
      "secondary_sources": [
        {
          "backup_urls": [
            {}
          ],
          "bitrate": 0,
          "bitrate_for3u8": true,
          "height": 0,
          "latency": 0,
          "passphrase": "string",
          "pbkeylen": 0,
          "stream_id": "string",
          "url": "string",
          "width": 0
        }
      ],
      "sources": [
        {
          "backup_urls": [
            {}
          ],
          "bitrate": 0,
          "bitrate_for3u8": true,
          "enable_snapshot": true,
          "height": 0,
          "latency": 0,
          "passphrase": "string",
          "pbkeylen": 0,
          "stream_id": "string",
          "url": "string",
          "width": 0
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live ModifyOttChannelInfoInput/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  "app_name": "test",
  "domain": "push.testott.hls.com",
  "id": "test-abc",
  "result_code": "LIVE.103011019",
  "result_msg": "The resource to access is not exists"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
