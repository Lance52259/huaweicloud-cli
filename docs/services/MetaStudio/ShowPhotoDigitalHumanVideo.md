# ShowPhotoDigitalHumanVideo

该接口用于查询照片分身数字人视频制作任务详情。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/photo-digital-human-videos/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --job_id
    required    string    path    任务ID。
  --show_script
    optional    boolean    query    是否需要返回剧本参数配置。
```

## 请求示例

1. 执行 `hcloud MetaStudio ShowPhotoDigitalHumanVideo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowPhotoDigitalHumanVideo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "show_script": true
  }
}
```

```bash
hcloud MetaStudio ShowPhotoDigitalHumanVideo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
  state
    string    任务的状态。
    * WAITING：等待
    * PROCESSING：处理中
    * SUCCEED：成功
    * FAILED：失败
    * CANCELED：取消
    * BLOCK: 冻结
  job_type
    string    任务类型。
    * 2D_DIGITAL_HUMAN_VIDEO: 分身数字人视频制作任务
    * DIGITAL_HUMAN_PHOTO_VIDEO: 照片数字人视频制作任务
  start_time
    string    数字人视频制作开始时间。
  end_time
    string    数字人视频制作结束时间。
  duration
    number    **参数解释**：
    数字人视频内容时长。
  output_asset_config.asset_id
    string    输出视频资产ID。
  output_asset_config.asset_name
    string    输出视频资产名称。
  output_asset_config.cover_url
    string    视频封面URL。
  output_asset_config.preview_video_url
    string    预览视频下载URL。URL有效期24小时。
    > * 分身数字人视频制作不支持预览。
  error_info.error_code
    string    错误码。
  error_info.error_msg
    string    错误描述。
  create_time
    string    任务创建时间。
  lastupdate_time
    string    任务更新时间。
  script_id
    string    剧本ID。
  human_image
    string    人物照片，需要Base64编码。
  voice_config.voice_asset_id
    string    **参数解释**：
    音色资产ID，可以从资产库中查询。
    音色ID的查询操作，详见[查询预置音色ID](metastudio_02_0054.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及。
  voice_config.speed
    integer    **参数解释**：
    语速。50表示0.5倍语速，100表示正常语速，200表示2倍语速。
    当取值为“100”时，表示一个成年人的正常语速，约为250字/分钟。
    
    **约束限制**：
    不涉及。
  voice_config.pitch
    integer    **参数解释**：
    音高。
    **约束限制**：
    不涉及。
  voice_config.volume
    integer    **参数解释**：
    音量。
    **约束限制**：
    不涉及。
  video_config.codec
    string    视频编码格式及视频文件格式。
    * H264：h264编码，输出mp4文件
  video_config.bitrate
    integer    **参数解释**：
    输出平均码率。
    
    单位：kbps。
    
    最小值40，最大值30000。
  video_config.frame_rate
    string    帧率。
    
    单位：FPS。
  shoot_scripts.[N]
    array<string>    剧本参数配置。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2022-11-30T06:59:56Z",
  "duration": 60,
  "end_time": "2022-01-18T16:30:36Z",
  "job_id": "26f06524-4f75-4b3a-a853-b649a21aaf66",
  "lastupdate_time": "2022-11-30T07:00:09Z",
  "output_asset_config": {
    "asset_id": "942e65a5fd219a2e01fb08d881cfadb9",
    "asset_name": "One Day",
    "cover_url": "https://{endpoint}/0d697589d98091f12f92c0073501cd79/942e65a5fd219a2e01fb08d881cfadb9/20d367508e62d3d4ad608cedbe81bd35.png?AccessKeyId=XCQKTA8IWQPCAUQS4SDA\u0026Expires=1671241457\u0026Signature=zVGMVbI5ji9rr8epD1Cir5OGIRk%3D"
  },
  "script_id": "4b5b6effcf3b4c72a0baccb265111765",
  "shoot_scripts": [
    {
      "sequence_no": 0,
      "shoot_script": {
        "text_config": {
          "text": "大家好，我是云玲。"
        }
      }
    }
  ],
  "start_time": "2022-01-18T16:29:36Z",
  "state": "SUCCESS",
  "video_config": {
    "bitrate": 5000,
    "codec": "H264",
    "frame_rate": 30
  },
  "voice_config": {
    "pitch": 100,
    "speed": 100,
    "voice_asset_id": "f5e6a13eab4443fa85421191ad061780",
    "volume": 140
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "MSS.00000002",
  "error_msg": "Not Found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
