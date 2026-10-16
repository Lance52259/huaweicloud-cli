# ShowVideoCuttingTask

show task

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/image/video-cutting/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务id
```

## 请求示例

```bash
hcloud Image ShowVideoCuttingTask --cli-profile=profileName --project_id=value --task_id=value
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
  config.common.inference.segment_info
    array    视频剪切服务推理分段参数
  config.common.inference.segment_info.duration
    number    视频分段持续时间
  config.common.inference.segment_info.gif_compress
    number    gif分辨率压缩率，gif最终分辨率为最终合成视频分辨率*gif_compress
  config.common.inference.segment_info.speed
    number    视频或gif倍速，默认1
  config.common.inference.segment_info.start_time
    number    视频分段起始时间
  config.common.inference.segment_info.to_gif
    integer    视频剪切服务生成视频或gif开关，1生成gif，0生成视频，默认为视频
  create_time
    string    任务创建时间，格式为ISO8601：YYYY-MM-DDThh:mm:ssZ
  input
    string    -
  input.data
    array    任务的输入详情。针对不同的输入类型有不同的配置。
  input.data.bucket
    string    OBS桶名，当输入为obs类型时必填。
  input.data.key
    string    数据标识。多输入场景下必选，值由算法定义；单输入场景非必选。
  input.data.path
    string    OBS的路径，当输入为obs类型时必填。
  input.data.url
    string    url输入源的地址，当输入为url类型时必填。
    长度不超过1000。
  input.type
    string    任务的输入类型。可选类型有obs（对象存储服务存储的文件），url（指定的文件地址）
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
        "segment_info": [
          {
            "duration": 5,
            "gif_compress": 0.5,
            "speed": 1,
            "start_time": 3.1,
            "to_gif": 1
          }
        ]
      }
    }
  },
  "create_time": "string",
  "input": {
    "data": [
      {
        "bucket": "string",
        "key": "string",
        "path": "string",
        "url": "string"
      }
    ],
    "type": "string"
  },
  "output": {
    "obs": {
      "bucket": "string",
      "path": "string"
    }
  },
  "state": "string",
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
