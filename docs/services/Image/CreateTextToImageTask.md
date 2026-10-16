# CreateTextToImageTask

Create Task

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/image/text-to-image/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config.common.inference.prompt
    required    string    body    文生图引导词
  --output.obs.bucket
    required    string    body    任务运行结果输出的OBS桶名。
  --output.obs.path
    required    string    body    任务运行结果输出的OBS路径。
  --callback.url
    optional    string    body    回调url地址，用于通知客户任务运行结束。
  --config.common.inference.image_nums
    optional    integer    body    生成图片数量，支持1-4张，默认为1
  --config.common.inference.resolution
    optional    string    body    生成图片分辨率，限定字符串"512\*768","768\*512","512\*512"，默认"512\*512"
  --config.common.inference.seed
    optional    integer    body    随机数种子
```

## 请求示例

1. 执行 `hcloud Image CreateTextToImageTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Image CreateTextToImageTask --skeleton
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
          "image_nums": 1,
          "prompt": "value",
          "resolution": "value",
          "seed": 1
        }
      }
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
hcloud Image CreateTextToImageTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "01676476800_66efa2535dde464faa801b378eb652e1"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIP.0500",
  "error_msg": "Failed to complete the request because of an internal service error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
