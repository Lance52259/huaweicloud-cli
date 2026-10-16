# CreateVideoObjectMaskingTask

创建视频脱敏除任务，将输入视频的图像敏感信息模糊化，包括视频中的人脸和车牌

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/image/video-object-masking/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config.common.inference.scene_type
    required    string    body    擦除场景，可选车内或车外场景【inside,outside】
  --input.type
    required    string    body    任务的输入类型。可选类型有obs（对象存储服务存储的文件），url（指定的文件地址）
  --output.obs.bucket
    required    string    body    任务运行结果输出的OBS桶名。
  --output.obs.path
    required    string    body    任务运行结果输出的OBS路径。
  --callback.url
    optional    string    body    回调url地址，用于通知客户任务运行结束。
  --config.common.inference.outcome_name
    optional    string    body    用户自定义产物名，无此项输入时，输出路径为{output结构体中指定输出path}/{task_id}/{task_id}.mp4；有此项输入时，输出路径为{output结构体中指定输出path}/{outcome_name}.mp4，自定义产物路径最多可定义5层文件夹目录。
  --config.common.inference.pass_through
    optional    string    body    透传客户信息
  --input.data.[N].bucket
    optional    string    body    OBS桶名，当输入为obs类型时必填。
  --input.data.[N].key
    optional    string    body    数据标识。多输入场景下必选，值由算法定义；单输入场景非必选。
  --input.data.[N].path
    optional    string    body    OBS的路径，当输入为obs类型时必填。
  --input.data.[N].url
    optional    string    body    url输入源的地址，当输入为url类型时必填。
    长度不超过1000。
```

## 请求示例

1. 执行 `hcloud Image CreateVideoObjectMaskingTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Image CreateVideoObjectMaskingTask --skeleton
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
          "outcome_name": "value",
          "pass_through": "value",
          "scene_type": "value"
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
hcloud Image CreateVideoObjectMaskingTask --cli-profile=profileName --cli-jsonInput=request.json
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
