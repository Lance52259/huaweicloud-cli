# CreateImageHighresolutionMattingTask

创建图像高清抠图任务，将输入的高清图像中的商品主体从原图中扣取出来，输出商品主体图片或者蒙版。

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/image/image-highresolution-matting/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config.common.inference.return_type
    required    string    body    是否只返回处理结果的alpha通道，"foreground"代表返回带alpha通道的前景图片，"alpha"字符串代表仅返回alpha通道
  --input.type
    required    string    body    任务的输入类型。可选类型为url（指定的文件地址）
  --output.obs.bucket
    required    string    body    任务运行结果输出的OBS桶名。
  --output.obs.path
    required    string    body    任务运行结果输出的OBS路径。
  --callback.url
    optional    string    body    回调url地址，用于通知客户任务运行结束。
  --config.common.inference.coord.[N]
    optional    array<integer>    body    指定抠图区域坐标，默认全图，示例：[x_min,y_min,x_max,y_max]
  --input.data.[N].key
    optional    string    body    数据标识。多输入场景下必选，值由算法定义；单输入场景非必选。
  --input.data.[N].url
    optional    string    body    url输入源的地址，当输入为url类型时必填。
    长度不超过1000。输入的图片大小不能大于20M，长边不能大于10000px。
```

## 请求示例

1. 执行 `hcloud Image CreateImageHighresolutionMattingTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Image CreateImageHighresolutionMattingTask --skeleton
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
          "coord": [
            {}
          ],
          "return_type": "value"
        }
      }
    },
    "input": {
      "data": [
        {
          "key": "value",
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
hcloud Image CreateImageHighresolutionMattingTask --cli-profile=profileName --cli-jsonInput=request.json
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
  "error_code": "AIP.0004",
  "error_msg": "The service does not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
