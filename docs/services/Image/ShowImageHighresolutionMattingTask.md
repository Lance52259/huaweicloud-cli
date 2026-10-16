# ShowImageHighresolutionMattingTask

查询图像高清抠图任务，返回参数配置以及任务状态信息。

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/image/image-highresolution-matting/tasks/{{task_id}}`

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
hcloud Image ShowImageHighresolutionMattingTask --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "callback": {
    "url": "http://xxxxxxx/callback"
  },
  "config": {
    "common": {
      "inference": {
        "coord": [
          100,
          100,
          500,
          500
        ],
        "return_type": "foreground"
      }
    }
  },
  "create_time": "2023-03-11T07:34:17Z",
  "input": {
    "data": [
      {
        "url": "https://xxxxxx/test.jpg"
      }
    ],
    "type": "url"
  },
  "output": {
    "obs": {
      "bucket": "xxxxxx",
      "path": "xxxxxx/"
    }
  },
  "state": "SUCCEEDED",
  "task_id": "01678464000_24b47a883d8b4c3cae9b54413302e504",
  "update_time": "2023-03-11T07:34:19Z"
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
