# ShowTextToImageTask

show task

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/image/text-to-image/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
```

## 请求示例

```bash
hcloud Image ShowTextToImageTask --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  callback
    string    -
  callback.url
    string    回调url地址，用于通知客户任务运行结束。
  config
    string    -
  config.common
    string    -
  config.common.inference
    string    作业运行时指定的具体的自定义配置项，整体呈json格式，具体配置项参见相应微服务的说明。
  config.common.inference.image_nums
    integer    生成图片数量，支持1-4张，默认为1
  config.common.inference.prompt
    string    文生图引导词
  config.common.inference.resolution
    string    生成图片分辨率，限定字符串"512\*768","768\*512","512\*512"，默认"512\*512"
  config.common.inference.seed
    integer    随机数种子
  create_time
    string    任务创建时间，格式为ISO8601：YYYY-MM-DDThh:mm:ssZ
  output
    string    -
  output.obs
    string    任务运行结果输出的OBS配置参数。
  output.obs.bucket
    string    任务运行结果输出的OBS桶名。
  output.obs.path
    string    任务运行结果输出的OBS路径。
  state
    string    任务当前的状态，分别为SUCCEEDED（运行成功），FAILED（运行失败），RUNNING（运行中）。
  task_id
    string    任务id
  update_time
    string    任务更新时间，格式为ISO8601：YYYY-MM-DDThh:mm:ssZ
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "callback": {
    "url": "string"
  },
  "config": {
    "common": {
      "inference": {
        "prompt": "公园",
        "resolution": "512*512",
        "seed": 8134
      }
    }
  },
  "create_time": "string",
  "output": {
    "obs": {
      "bucket": "string",
      "path": "string"
    }
  },
  "state": "SUCCEEDED",
  "task_id": "string",
  "update_time": "string"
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
