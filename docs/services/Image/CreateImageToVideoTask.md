# CreateImageToVideoTask

Create Task

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/image/image-to-video/tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --config.common.inference.image_config.animation_duration
    optional    number    body    动画转场时间，默认1s
  --config.common.inference.image_config.bgm_url
    optional    string    body    背景音乐url
  --config.common.inference.image_config.fps
    optional    integer    body    视频帧率，默认30
  --config.common.inference.image_config.gif_compress
    optional    number    body    gif分辨率压缩率，gif最终分辨率为最终合成视频分辨率*gif_compress
  --config.common.inference.image_config.image_durations.[N]
    optional    array<number>    body    图像展示时间List
  --config.common.inference.image_config.resolution.[N]
    optional    array<integer>    body    分辨率
  --config.common.inference.image_config.to_gif
    optional    integer    body    生成视频或gif开关，1生成gif，0生成视频，默认为视频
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

1. **获取操作参数JSON骨架**

执行 `hcloud Image CreateImageToVideoTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Image CreateImageToVideoTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "callback": {
      "url": "value"
    },
    "config": {
      "common": {
        "inference": {
          "image_config": {
            "animation_duration": 1,
            "bgm_url": "https://iva-test-ml.obs.cn-north-7.ulanqab.huawei.com/bgm/ChristmasHolidays.mp3",
            "fps": 25,
            "gif_compress": 1,
            "image_durations": [
              {}
            ],
            "resolution": [
              {}
            ],
            "to_gif": 0
          }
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Image CreateImageToVideoTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
