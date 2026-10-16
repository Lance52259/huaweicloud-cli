# CreateExtractTask

创建视频解析任务，解析视频元数据。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/extract-metadata`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --encryption.hls_encrypt.algorithm
    optional    string    body    加密算法。
    - AES-128-CTR
    - AES-128-CBC
    - SM4CBC
    
    默认值：AES-128-CTR
  --encryption.hls_encrypt.iv
    optional    string    body    初始向量，base64binary，随机数
  --encryption.hls_encrypt.key
    optional    string    body    内容加密秘钥
  --encryption.hls_encrypt.url
    optional    string    body    秘钥获取服务的地址
  --encryption.multidrm.content_id
    optional    string    body    唯一标识
  --encryption.multidrm.drm_list.[N]
    optional    array<string>    body    HLS视频加密控制参数。
    
    取值如下：
    - PLAYREADY
    - CHINA_DRM
    - WIDEVINE
  --encryption.multidrm.emi
    optional    integer    body    定义加密方式。
    
    取值如下：
    - 16418(AES-128,CBC)
    - 16420(AES-128,CTR)
    - 16422(SM4CBC)
  --encryption.multidrm.encrypt_audio
    optional    integer    body    音频加密开关。
    
    取值如下：
    - 0：标识音频不加密。
    - 1：标识音频加密。
    
    默认值：0。
    该参数只对dash有效。
  --encryption.multidrm.streaming_mode
    optional    string    body    定义数据流的类型，取值为DASH或HLS
  --encryption.preview_duration
    optional    integer    body    加密预览时长, 单位秒(S), 0 - preview_duration之间的内容不加密
  --input.bucket
    optional    string    body    OBS的bucket名称。
  --input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --output.bucket
    optional    string    body    OBS的bucket名称。
  --output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --output.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --output.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --sync
    optional    integer    body    是否同步处理,
    - 0：排队处理
    - 1：同步处理
    
    默认值：0
  --user_data
    optional    string    body    用户自定义数据。
```

## 请求示例

1. 执行 `hcloud MPC CreateExtractTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateExtractTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "encryption": {
      "hls_encrypt": {
        "algorithm": "value",
        "iv": "value",
        "key": "value",
        "url": "value"
      },
      "multidrm": {
        "content_id": "value",
        "drm_list": [
          {}
        ],
        "emi": 1,
        "encrypt_audio": 1,
        "streaming_mode": "value"
      },
      "preview_duration": 1
    },
    "input": {
      "bucket": "value",
      "file_name": "value",
      "location": "value",
      "object": "value"
    },
    "output": {
      "bucket": "value",
      "file_name": "value",
      "location": "value",
      "object": "value"
    },
    "sync": 1,
    "user_data": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC CreateExtractTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID
  status
    string    任务状态
  create_time
    string    任务创建时间
  output.bucket
    string    OBS的bucket名称。
  output.location
    string    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  output.object
    string    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  output.file_name
    string    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  output_file_name
    string    解析文件名称
  description
    string    任务描述，如当任务异常时，此字段为异常的具体信息
  metadata.size
    integer    文件大小。
  metadata.duration_ms
    number    视频时长，带小数位显示。单位：秒。
  metadata.duration
    integer    视频时长。单位：秒。
  metadata.format
    string    文件封装格式。
  metadata.md5
    string    视频的 md5 值。
  metadata.bitrate
    integer    总码率。单位：bit/秒
  metadata.video.[N].width
    integer    视频宽度
  metadata.video.[N].height
    integer    视频高度
  metadata.video.[N].bitrate
    integer    视频码率，单位: kbit/s
  metadata.video.[N].bitrate_bps
    integer    视频码率，单位: bit/s
  metadata.video.[N].frame_rate
    integer    帧率。
    
      取值范围：0或[5,60]，0表示自适应。
    
      单位：帧每秒。
    
      > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  metadata.video.[N].codec
    string    视频编码格式
  metadata.video.[N].dynamic_range
    string    片源动态范围类型。
    
    取值如下：
    - SDR
    - HDR10
    - CUVA_HDR
  metadata.video.[N].peak_bitrate
    integer    视频峰值码率，值与索引文件内的视频峰值码率保持一致。
  metadata.video.[N].duration
    string    视频流时长，单位：秒
  metadata.video.[N].duration_ms
    string    视频流时长，单位：毫秒
  metadata.video.[N].rotate
    number    视频拍摄时的选择角度，单位：度。
  metadata.audio.[N].language
    string    声轨语言。
  metadata.audio.[N].codec
    string    音频编码格式
  metadata.audio.[N].sample
    integer    音频采样率
  metadata.audio.[N].channels
    integer    音频信道
  metadata.audio.[N].sky_switch
    integer    是否开启了天空音。
  metadata.audio.[N].bitrate
    integer    音频码率，单位: kbit/s
  metadata.audio.[N].bitrate_bps
    integer    音频码率，单位: bit/s
  metadata.audio.[N].volume_adjust
    string    表示音量的调节方式
    
    取值如下：
    - up
    - original
    - down
  metadata.audio.[N].volume
    string    输出的音频平均音量
  metadata.audio.[N].file_size
    integer    媒体流文件大小，单位kb
  metadata.audio.[N].duration
    string    音频流时长，单位：秒
  metadata.audio.[N].duration_ms
    string    音频流时长，单位：毫秒
  metadata.audio.[N].embed_video
    integer    音频是否合入到视频文件中，
    取值如下：
    
    - 0：否。
    - 1：是，
    
    单位kbps
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "string",
  "description": "string",
  "metadata": {
    "audio": [
      {
        "bitrate": 0,
        "bitrate_bps": 0,
        "channels": 0,
        "codec": "string",
        "duration": "string",
        "duration_ms": "string",
        "embed_video": 0,
        "file_size": 0,
        "language": "string",
        "sample": 0,
        "sky_switch": 0,
        "volume": "string",
        "volume_adjust": "up"
      }
    ],
    "bitrate": 0,
    "duration": 0,
    "duration_ms": 0,
    "format": "string",
    "md5": "string",
    "size": 0,
    "video": [
      {
        "bitrate": 0,
        "bitrate_bps": 0,
        "codec": "string",
        "duration": "string",
        "duration_ms": "string",
        "dynamic_range": "SDR",
        "frame_rate": 0,
        "height": 0,
        "peak_bitrate": 0,
        "rotate": 0,
        "width": 0
      }
    ]
  },
  "output": {
    "bucket": "string",
    "file_name": "string",
    "location": "string",
    "object": "string"
  },
  "output_file_name": "string",
  "status": "string",
  "task_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
