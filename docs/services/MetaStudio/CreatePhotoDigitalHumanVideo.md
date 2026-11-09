# CreatePhotoDigitalHumanVideo

该接口用于创建照片分身数字人视频制作任务。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/photo-digital-human-videos`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --human_image
    required    string    body    人物照片，需要Base64编码。照片分辨率不超过1080P。
  --output_asset_config.asset_name
    required    string    body    **参数解释**：
    输出视频资产名称。
    > * 视频资产名称最大长度支持256；文件名称最大长度支持240（超过长度的会被舍弃）
    
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-256位。
    **默认取值**：
    不涉及。
  --shoot_scripts.[N]
    required    array<string>    body    剧本参数配置。
  --authorize_use_human_image
    optional    boolean    body    授权使用照片
  --background_music_config.music_asset_id
    optional    string    body    **参数解释**：
    音乐资产ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-64位。
    **默认取值**：
    不涉及。
  --background_music_config.volume
    optional    integer    body    **参数解释**：
    音乐音量。如100，表示音量100%，50表示音量50%。
    **约束限制**：
    不涉及。
  --callback_config.auth_type
    optional    string    body    认证类型。
    * NONE。URL中自带认证。
    * MSS_A。HMACSHA256签名模式，在URL中追加参数:secret,time_stamp。取值方式：secret=hmac_sha256(key, URI（callback_url）+ time_stamp)&time_stamp=hex(timestamp)
  --callback_config.callback_url
    optional    string    body    回调URL。
    
    回调请求body为json格式，带参数如下：
    
    result: SUCCEED或FAILED
    
    asset_id: 资产ID
    
    job_id: 任务
  --callback_config.key
    optional    string    body    密钥Key
  --id_card_image1
    optional    string    body    身份证国徽面照片，需要Base64编码。
  --id_card_image2
    optional    string    body    身份证人像面照片，需要Base64编码。
  --review_config.no_need_review
    optional    boolean    body    免审核。 目前仅白名单用户可使用此参数，非白名单用户跟随系统策略审核。
  --script_id
    optional    string    body    剧本ID。
    > * 如果shoot_scripts中shoot_script.script_type为"TEXT"，则台词以shoot_scripts中的文本为准；
    > * 如果shoot_scripts中shoot_script.script_type为"AUDIO"，则台词以script_id对应剧本中的音频为准。
  --video_config.bitrate
    optional    integer    body    **参数解释**：
    输出平均码率。
    
    单位：kbps。
    
    最小值40，最大值30000。
  --video_config.codec
    optional    string    body    视频编码格式及视频文件格式。
    * H264：h264编码，输出mp4文件
  --video_config.frame_rate
    optional    string    body    帧率。
    
    单位：FPS。
  --voice_config.pitch
    optional    integer    body    **参数解释**：
    音高。
    **约束限制**：
    不涉及。
  --voice_config.speed
    optional    integer    body    **参数解释**：
    语速。50表示0.5倍语速，100表示正常语速，200表示2倍语速。
    当取值为“100”时，表示一个成年人的正常语速，约为250字/分钟。
    
    **约束限制**：
    不涉及。
  --voice_config.voice_asset_id
    optional    string    body    **参数解释**：
    音色资产ID，可以从资产库中查询。
    音色ID的查询操作，详见[查询预置音色ID](metastudio_02_0054.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及。
  --voice_config.volume
    optional    integer    body    **参数解释**：
    音量。
    **约束限制**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio CreatePhotoDigitalHumanVideo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreatePhotoDigitalHumanVideo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "authorize_use_human_image": true,
    "background_music_config": {
      "music_asset_id": "a5d295cdb345c11bd9f36bc22ced3a7b",
      "volume": 0
    },
    "callback_config": {
      "auth_type": "NONE",
      "callback_url": "string",
      "key": "string"
    },
    "human_image": "/9j/4AAQSkZJRgABAQEAYABg...",
    "id_card_image1": "/9j/4AAQSkZJRgABAQEAYABg...",
    "id_card_image2": "/9j/4AAQSkZJRgABAQEAYABg...",
    "output_asset_config": {
      "asset_name": "string"
    },
    "review_config": {
      "no_need_review": true
    },
    "script_id": "2340518bf885433b88e135dd744d5b27",
    "shoot_scripts": [
      {}
    ],
    "video_config": {
      "bitrate": 0,
      "codec": "H264",
      "frame_rate": "24"
    },
    "voice_config": {
      "pitch": 0,
      "speed": 0,
      "voice_asset_id": "39b9cedccec1f19b33d8f7ce1a6d35b9",
      "volume": 0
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
hcloud MetaStudio CreatePhotoDigitalHumanVideo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "26f06524-4f75-4b3a-a853-b649a21aaf66"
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
