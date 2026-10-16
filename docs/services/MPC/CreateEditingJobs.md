# CreateEditingJobs

创建剪辑任务，用于将多个视频文件进行裁剪成多个视频分段，并且可以把这些视频分段合并成一个视频。
待剪辑的视频文件需要存储在与媒体处理服务同区域的OBS桶中，且该OBS桶已授权。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/editing/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --editing_settings.format
    optional    string    body    输出封装格式，HLS、MP4（默认MP4）
  --editing_settings.height
    optional    integer    body    输出高或短边，整型，输入小数向下取整，默认0，按源
    
    - 当 Width、Height 均为 0，则分辨率取片源分辨率；
    - 当 Width 为 0，Height 非 0，则 Width 按片源分辨率比例缩放；
    - 当 Width 非 0，Height 为 0，则 Height 按片源分辨率比例缩放；
    - 当 Width、Height 均非 0，则分辨率按用户指定。
  --editing_settings.reference
    optional    string    body    输出参考基准，可选，默认为空
    
    - NONE 输出分辨率按输入的第一个片源为主，码率按输出分辨率自适应，帧率固定输出25fps
    - MAX_BITRATE 按码率最大的输入片源参数为基准
    - MAX_RESOLUTION 按分辨率最大的输入片源参数为基准
  --editing_settings.resolution_adaptation
    optional    string    body    分辨率自适应策略, 选值：OPEN, CLOSE（默认OPEN）
    输入为OPEN时，width表示长边，height表示短边
    输入为CLOSE时，width表示宽度，height表示长度
  --editing_settings.resolution_upsample
    optional    string    body    分辨率上采样开关, 选值：ON, OFF（默认OFF）
  --editing_settings.width
    optional    integer    body    输出宽或长边，整型，输入小数向下取整，默认0，按源
    
    - 当 width、height 均为 0，则分辨率取片源分辨率；
    - 当 width 为 0，height 非 0，则 width 按片源分辨率比例缩放；
    - 当 width 非 0，height 为 0，则 height 按片源分辨率比例缩放；
    - 当 width、height 均非 0，则分辨率按用户指定。
  --inputs.[N].input.bucket
    optional    string    body    OBS的bucket名称。
  --inputs.[N].input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --inputs.[N].input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --inputs.[N].input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --inputs.[N].timeline_end
    optional    string    body    剪切结束时间，单位：秒。
  --inputs.[N].timeline_start
    optional    string    body    剪切开始时间，单位：秒。
  --metadata.[N].name
    optional    string    body    metadata名称
  --metadata.[N].value
    optional    string    body    metadata值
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
  --user_data
    optional    string    body    用户自定义数据
```

## 请求示例

1. 执行 `hcloud MPC CreateEditingJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateEditingJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "editing_settings": {
      "format": "value",
      "height": 1,
      "reference": "value",
      "resolution_adaptation": "value",
      "resolution_upsample": "value",
      "width": 1
    },
    "inputs": [
      {
        "input": {
          "bucket": "value",
          "file_name": "value",
          "location": "value",
          "object": "value"
        },
        "timeline_end": "value",
        "timeline_start": "value"
      }
    ],
    "metadata": [
      {
        "name": "value",
        "value": "value"
      }
    ],
    "output": {
      "bucket": "value",
      "file_name": "value",
      "location": "value",
      "object": "value"
    },
    "user_data": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC CreateEditingJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    接受任务后产生的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
