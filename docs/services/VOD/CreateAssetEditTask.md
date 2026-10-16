# CreateAssetEditTask

创建编辑任务

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/asset/editing/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --inputs.[N].asset_id
    required    string    body    媒资ID
  --inputs.[N].timeline_end
    required    string    body    剪切结束时间，单位：秒，最大长度支持32。
  --inputs.[N].timeline_start
    required    string    body    剪切开始时间，单位：秒，最大长度支持32。
  --editing_settings.format
    optional    string    body    输出封装格式，HLS、MP4（默认MP4）、MP3、MOV、FLV、AVI。
    不支持将视频文件输出成音频封装格式。
  --editing_settings.height
    optional    integer    body    输出高或短边，整型，输入小数向下取整，默认0，按源
    
    - 当Width、Height均为0，则分辨率取片源分辨率；
    - 当Width为0，Height非0，则Width按片源分辨率比例缩放；
    - 当Width非0，Height为0，则Height按片源分辨率比例缩放；
    - 当Width、Height 均非0，则分辨率按用户指定。
    - 当视频编码为H.264时，则height最小值为32，最大值为2880。
    - 当视频编码为H.265，则height最小值为160，最大值为2880。
  --editing_settings.reference
    optional    string    body    输出参考基准，可选，默认为NONE
    
    - NONE 输出分辨率按输入的第一个片源为主，码率按输出分辨率自适应
    - MAX_BITRATE 按码率最大的输入片源参数为基准
    - MAX_RESOLUTION 按分辨率最大的输入片源参数为基准
  --editing_settings.resolution_adaptation
    optional    boolean    body    分辨率自适应策略, 选值：true, false（默认true）
    输入为true时，width表示长边，height表示短边
    输入为false时，width表示宽度，height表示长度
  --editing_settings.resolution_upsample
    optional    boolean    body    分辨率上采样开关, 选值：true, false（默认false），若为false则按照原片源输出，分辨率不会上浮。
  --editing_settings.video_codec
    optional    integer    body    视频编码格式。
    取值如下：
    - 1：VIDEO_CODEC_H264
    - 2：VIDEO_CODEC_H265
  --editing_settings.width
    optional    integer    body    输出宽或长边，整型，输入小数向下取整，默认0，按源
    
    - 当width、height均为0，则分辨率取片源分辨率；
    - 当width为0，height非0，则width按片源分辨率比例缩放；
    - 当width非0，height为0，则height按片源分辨率比例缩放；
    - 当width、height均非0，则分辨率按用户指定。
    - 当视频编码为H.264时，则width最小值为32，最大值为4096。
    - 当视频编码为H.265，则width最小值为160，最大值为4096。
```

## 请求示例

1. 执行 `hcloud VOD CreateAssetEditTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD CreateAssetEditTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "editing_settings": {
      "format": "value",
      "height": 1,
      "reference": "value",
      "resolution_adaptation": true,
      "resolution_upsample": true,
      "video_codec": 1,
      "width": 1
    },
    "inputs": [
      {
        "asset_id": "value",
        "timeline_end": "value",
        "timeline_start": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD CreateAssetEditTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    编辑任务ID
  asset_id
    string    媒资ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_id": "string",
  "task_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
