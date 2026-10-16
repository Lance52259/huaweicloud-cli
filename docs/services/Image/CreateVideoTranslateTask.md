# CreateVideoTranslateTask

Create Task

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/image/video-translate/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --input.type
    required    string    body    任务的输入类型。可选类型有obs（对象存储服务存储的文件），url（指定的文件地址）
  --output.obs.bucket
    required    string    body    任务运行结果输出的OBS桶名。
  --output.obs.path
    required    string    body    任务运行结果输出的OBS路径。
  --callback.url
    optional    string    body    回调url地址，用于通知客户任务运行结束。
  --config.common.inference.rewrite
    optional    string    body    是否回写
  --config.common.inference.rewrite_config.background.background_font_color.[N]
    optional    array<integer>    body    文本字体颜色
  --config.common.inference.rewrite_config.background.box_color.[N]
    optional    array<integer>    body    文本背景框颜色
  --config.common.inference.rewrite_config.font_type
    optional    string    body    字体类型
  --config.common.inference.rewrite_config.rewrite_row_interval
    optional    number    body    字幕字体行间距
  --config.common.inference.rewrite_config.stroke.font_color.[N]
    optional    array<integer>    body    文本字体颜色
  --config.common.inference.rewrite_config.stroke.stroke_color.[N]
    optional    array<integer>    body    文本描边颜色
  --config.common.inference.rewrite_config.stroke.stroke_ratio
    optional    number    body    描边宽度
  --config.common.inference.target_language
    optional    string    body    字幕翻译目标语言
  --input.data.[N].bucket
    optional    string    body    OBS桶名，当输入为obs类型时必填。
  --input.data.[N].key
    optional    string    body    数据标识。多输入场景下必选，值由算法定义；单输入场景非必选。视频翻译场景，输入视频key为video；音频文件为audio；字幕文件为subtitle
  --input.data.[N].path
    optional    string    body    OBS的路径，当输入为obs类型时必填。
  --input.data.[N].url
    optional    string    body    url输入源的地址，当输入为url类型时必填。
    长度不超过1000。
```

## 请求示例

1. 执行 `hcloud Image CreateVideoTranslateTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Image CreateVideoTranslateTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "callback": {
      "url": "value"
    },
    "config": {
      "common": {
        "inference": {
          "rewrite": "value",
          "rewrite_config": {
            "background": {
              "background_font_color": [
                {}
              ],
              "box_color": [
                {}
              ]
            },
            "font_type": "value",
            "rewrite_row_interval": 1,
            "stroke": {
              "font_color": [
                {}
              ],
              "stroke_color": [
                {}
              ],
              "stroke_ratio": 1
            }
          },
          "target_language": "value"
        }
      }
    },
    "input": {
      "data": [
        {
          "bucket": "value",
          "key": "value",
          "path": "value",
          "url": "value"
        }
      ],
      "type": "value"
    },
    "output": {
      "obs": {
        "bucket": "value",
        "path": "value"
      }
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Image CreateVideoTranslateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务唯一标识
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "01664208000_88007d67110248ebb0b5816badc023fe"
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
