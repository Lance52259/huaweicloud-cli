# ShowVideoTaggingMediaTask

查询视频标签任务详情，返回参数配置以及任务状态信息。

- 云服务：Image（Image）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/image/video-tagging-media/tasks/{{task_id}}`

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
hcloud Image ShowVideoTaggingMediaTask --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config": {
    "common": {
      "inference": {
        "language": "zh",
        "use_celebrity": "true",
        "use_landmark": "true",
        "use_logo": "true",
        "use_ocr": "true",
        "use_sis": "true",
        "use_tagging": "true",
        "video_title": " "
      }
    }
  },
  "create_time": "2023-03-17T02:12:15Z",
  "input": {
    "data": [
      {
        "bucket": "xxxxxx",
        "path": "xxx/test.mp4"
      }
    ],
    "type": "obs"
  },
  "output": {
    "obs": {
      "bucket": "xxxxxx",
      "path": "xxx/"
    }
  },
  "state": "SUCCEEDED",
  "task_id": "01678982400_bb3e26a79d2e4eb6ad2532a74116fcf4",
  "update_time": "2023-03-17T02:12:25Z"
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
