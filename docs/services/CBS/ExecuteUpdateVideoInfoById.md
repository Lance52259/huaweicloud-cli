# ExecuteUpdateVideoInfoById

通过该接口配置视频

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/digital-human/video/{{video_id}}/info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --video_id
    required    string    path    视频id
  --character_config.character_id
    required    string    body    形象id
  --read_config.read_type
    required    integer    body    播报选项：
    0：纯文本播报（使用read_content 字段）
    1：插图播报（使用image_read_configs字段）
    3：自定义音频播报（使用audio字段）
    会根据选项进行具体的字段校验
  --tts_config.delay
    required    number    body    段首停顿时间。
    范围：0~60；
    单位：秒
    默认：0
  --tts_config.property
    required    string    body    用于设置音色
  --tts_config.speed
    required    number    body    用户设置音速
  --tts_config.volume
    required    integer    body    用于设置音量
  --video_config.background_id
    required    string    body    背景id
  --character_config.position.x
    optional    integer    body    像素坐标x
  --character_config.position.y
    optional    integer    body    像素坐标x
  --read_config.audio_url
    optional    string    body    用户的音频文件obs地址，为https格式（如：https://cbs-digital-human-cn-north-4.obs.myhuaweicloud.com:443/audio.wav），当字段不为空时，表示将使用用户自己的音频文件。 
    不支持PPT和图片播报，不支持字幕。音频格式文件格式为wav
    音频最长支持20分钟，支持100m大小
    注意：该功能的使用需要用户启动OBS授权
  --read_config.character_position
    optional    integer    body    0：左
    1：中
    2：右
    默认：1
  --read_config.image_frame_id
    optional    string    body    播报框id
  --read_config.image_read_configs.[N].image_id
    optional    string    body    图片id
  --read_config.image_read_configs.[N].read_content
    optional    string    body    播报内容，长度为1~2500
  --read_config.image_read_configs.[N].resolution.x
    optional    integer    body    像素x
  --read_config.image_read_configs.[N].resolution.y
    optional    integer    body    像素y
  --read_config.read_content
    optional    string    body    纯文本播报内容
  --read_config.read_content_paragraph_interval
    optional    integer    body    段落播报间隔
    单位：ms
    范围：0~5000
    默认：400
  --tts_config.audio_format
    optional    string    body    语音格式头：wav、mp3、pcm
    默认：wav
  --tts_config.pitch
    optional    string    body    音高。
    取值范围： -500~500
    默认值：0
  --tts_config.sample_rate
    optional    string    body    采样率：16000、8000
    默认：8000
  --tts_config.tts_source
    optional    integer    body    tts来源：
    0：huawei
    1：ali
    2：用户克隆声音
    默认：0
  --video_config.logo_id
    optional    string    body    图标id
  --video_config.resolution_type
    optional    integer    body    画面分辨率：
    0: 宽屏landscape（默认）
    1: 竖屏portrait
  --video_config.show_subtitles
    optional    boolean    body    是否显示字幕
    默认：false
```

## 请求示例

1. 执行 `hcloud CBS ExecuteUpdateVideoInfoById --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBS ExecuteUpdateVideoInfoById --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "character_config": {
      "character_id": "value",
      "position": {
        "x": 1,
        "y": 1
      }
    },
    "read_config": {
      "audio_url": "value",
      "character_position": 1,
      "image_frame_id": "value",
      "image_read_configs": [
        {
          "image_id": "value",
          "read_content": "value",
          "resolution": {
            "x": 1,
            "y": 1
          }
        }
      ],
      "read_content": "value",
      "read_content_paragraph_interval": 1,
      "read_type": 1
    },
    "tts_config": {
      "audio_format": "value",
      "delay": 1,
      "pitch": "value",
      "property": "value",
      "sample_rate": "value",
      "speed": 1,
      "tts_source": 1,
      "volume": 1
    },
    "video_config": {
      "background_id": "value",
      "logo_id": "value",
      "resolution_type": 1,
      "show_subtitles": true
    }
  },
  "path": {
    "project_id": "value",
    "video_id": "value"
  }
}
```

```bash
hcloud CBS ExecuteUpdateVideoInfoById --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    string    创建时间
  update_time
    string    更新时间
  error_msg
    string    错误信息 如:
    {\"error_code\":\"0001\",\"error_msg\":\"播报内容超过10分钟，请重新调整播报内容。\"}
  id
    string    -
  name
    string    视频名称
  progress
    integer    视频生成进度
    0~100
  status
    integer    0：未初始化
    1：生成中
    2：生成成功
    3：生成失败
  subtitle_url
    string    字幕地址
  video_url
    string    视频的obs地址，当视频生成成功时返回
  video_shot
    string    视频截图地址，jpg格式
    分辨率480 * 270
    当status=2：生成成功时返回
  character_config.character_id
    string    形象id
  character_config.position.x
    integer    像素坐标x
  character_config.position.y
    integer    像素坐标x
  compose_actions.[N]
    array<integer>    合成动作，如果不为空，则表示可以进行合成操作
  read_config.image_read_configs.[N]
    array<string>    图片播报配置
  read_config.ppt_read_configs.[N]
    array<string>    ppt播报配置
  read_config.read_type
    integer    播报选项：
    0：纯文本播报
    1：图片播报
    2：ppt播报
    默认：0
    配置哪项会校验哪项是否为空
  read_config.read_content
    string    纯文本播报内容。
    换行符会按400ms的静音进行分割
  read_config.character_position
    integer    0：左
    1：中
    2：右
  read_config.read_content_paragragh_times.[N]
    array<integer>    read_content 每段播报时间
  tts_config.property
    string    用于设置音色
  tts_config.speed
    number    用户设置音速
  tts_config.volume
    integer    用于设置音量
  tts_config.delay
    number    段首停顿时间。
    范围：0~60；
    单位：秒
    默认：0
  tts_config.pitch
    string    音高。
    取值范围： -500~500
    默认值：0
  tts_config.audio_format
    string    语音格式头：wav、mp3、pcm
    默认：wav
  tts_config.sample_rate
    string    采样率：16000、8000
    默认：8000
  tts_config.tts_source
    integer    tts来源：
    0：huawei
    1：ali
    2：用户克隆声音
    默认：0
  video_config.background_id
    string    背景id
  video_config.logo_id
    string    图标id
  video_config.show_subtitles
    boolean    是否显示字幕
    默认：false
  video_config.resolution_type
    integer    画面分辨率：
    0: 宽屏landscape（默认）
    1: 竖屏portrait
  video_config.background_url
    string    背景图片地址，取默认背景的第一张
  video_config.image_frame_url
    string    播报框地址
    和background绑定，如果使用用户自定义背景，则使用演播厅框
  video_config.logo_url
    string    logo地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "character_config": {
    "character_id": "xiaoya_suit_grey_stand",
    "position": {
      "x": 371,
      "y": 950
    }
  },
  "id": "05abb2e4-613e-4c42-a10c-70e87eaabaa5",
  "name": "ceshi5",
  "read_config": {
    "audio_url": "https://aug-shenzhen.obs.cn-north-4.myhuaweicloud.com:443/tts.wav",
    "character_position": 0,
    "image_frame_id": "white_16vs9",
    "image_read_configs": [
      {
        "image_id": "d60acfdd-95df-4748-b5ad-8165f697813d",
        "name": "fdsa",
        "read_content": "1111213第一段文本播报一下，第一段文本播报一下，第一段文本播报一下，第一段文本播报一下，第一段文本播报一下，第一段文本播报一下",
        "resolution": {
          "x": 1102,
          "y": 620
        }
      },
      {
        "image_id": "aac35c42-f217-4ead-9995-57cee32b7a56",
        "name": "1245",
        "read_content": "看下第二张图片吧111111111",
        "resolution": {
          "x": 1102,
          "y": 620
        }
      }
    ],
    "ppt_read_configs": [],
    "read_type": 1
  },
  "status": 2,
  "tts_config": {
    "audio_format": "wav",
    "delay": 0,
    "property": "zhiqian",
    "sample_rate": "16000",
    "speed": 0,
    "tts_source": 1,
    "volume": 50
  },
  "video_config": {
    "background_id": "94e06659-75f6-461a-abb5-be83bc95a58a",
    "resolution_type": 0,
    "show_subtitles": false
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CBS.0003",
  "error_msg": "This resource Id:[33dbe0e2-bb9b-4efc-a420-34acd78a5bb6] does not exist."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CBS.0004",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
