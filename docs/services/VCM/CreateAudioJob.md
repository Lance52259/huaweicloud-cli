# CreateAudioJob

该接口用于创建语音内容审核的作业。

- 云服务：VCM（VCM）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/services/audio-moderation/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --input.type
    required    string    body    视频数据的输入类型：
    - obs：表示从华为云 OBS 中读取视频数据。
    - url：表示从指定的 URL 地址中读取视频数据。
  --name
    required    string    body    作业名称，只能由字母（a～zA～Z）、数字（0～9）、中划线（-）、下划线（_）组成，长度范围为[1，100]。
  --service_version
    required    string    body    功能版本为“1.0”。
  --description
    optional    string    body    作业描述信息，最大长度为500字符长度。
  --input.data.[N].bucket
    optional    string    body    type为obs时输入参数
    
    OBS桶名称。
  --input.data.[N].path
    optional    string    body    type为obs时输入参数
    
    OBS桶内的路径，例如“output/c1.mp4”。
  --input.data.[N].url
    optional    string    body    type为url时输入参数
    
    视频数据的URL，目前支持OBS URL，且需要设置该URL对匿名用户可读权限。
  --output.hosting.check_obs_after_end_state
    optional    boolean    body    True表示校验obs。
  --output.hosting.obs.bucket
    optional    string    body    obs桶名称
  --output.hosting.obs.path
    optional    string    body    输出obs路径
  --output.hosting.result_json_overdue_at
    optional    string    body    托管文件result.json的过期日期，文件默认保存48小时。
    
    result.json文件生成且未过期时，会有这个字段。
  --output.obs.bucket
    optional    string    body    存储结果文件的OBS桶名。
  --output.obs.path
    optional    string    body    结果文件的OBS桶内路径，例如“output/”。
  --service_config.common.categories
    optional    string    body    检测场景。
    - politics：政治人物的检测。
    - porn：涉黄内容元素的检测。
    可通过配置上述场景，来完成对应场景元素的检测。
```

## 请求示例

1. 执行 `hcloud VCM CreateAudioJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VCM CreateAudioJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "input": {
      "data": [
        {
          "bucket": "value",
          "path": "value",
          "url": "value"
        }
      ],
      "type": "value"
    },
    "name": "value",
    "output": {
      "hosting": {
        "check_obs_after_end_state": true,
        "obs": {
          "bucket": "value",
          "path": "value"
        },
        "result_json_overdue_at": "value"
      },
      "obs": {
        "bucket": "value",
        "path": "value"
      }
    },
    "service_config": {
      "common": {
        "categories": "value"
      }
    },
    "service_version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VCM CreateAudioJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    作业 ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "id": "f0262988822c4fb1ad48afce869f9d1f"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IVA.0004",
  "error_msg": "The request param is invalid.[service_version] is required and cannot be empty"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
