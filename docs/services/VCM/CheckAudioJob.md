# CheckAudioJob

该 API 用于查询并显示单个作业详情。

- 云服务：VCM（VCM）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/services/audio-moderation/tasks/{{task_id}}`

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
hcloud VCM CheckAudioJob --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    作业ID.
  description
    string    作业描述
  state
    string    作业状态：
      - PENDING_CREATE：等待中
      - SCHEDULING：调度中
      - CREATE_FAIL：创建失败
      - STARTING：启动中
      - RUNNING：运行中
      - SUCCEEDED：运行成功
      - FAILED：运行失败
      - PENDING_DELETE：删除中
      - DELETE_FAIL：删除失败
      - ABNORMAL：运行异常
  name
    string    作业名称.
  service_config.common.categories
    string    检测场景。
    - politics：政治人物的检测。
    - porn：涉黄内容元素的检测。
    可通过配置上述场景，来完成对应场景元素的检测。
  input.type
    string    视频数据的输入类型：
    - obs：表示从华为云 OBS 中读取视频数据。
    - url：表示从指定的 URL 地址中读取视频数据。
  input.data.[N].bucket
    string    type为obs时输入参数
    
    OBS桶名称。
  input.data.[N].path
    string    type为obs时输入参数
    
    OBS桶内的路径，例如“output/c1.mp4”。
  input.data.[N].url
    string    type为url时输入参数
    
    视频数据的URL，目前支持OBS URL，且需要设置该URL对匿名用户可读权限。
  output.obs.bucket
    string    存储结果文件的OBS桶名。
  output.obs.path
    string    结果文件的OBS桶内路径，例如“output/”。
  output.hosting.obs.[N].bucket
    string    obs桶名称
  output.hosting.obs.[N].path
    string    输出obs路径
  output.hosting.result_json_overdue_at
    string    托管文件result.json的过期日期，文件默认保存48小时。
    
    result.json文件生成且未过期时，会有这个字段。
  output.hosting.check_obs_after_end_state
    boolean    True表示校验obs。
  service_version
    string    服务版本
  created_at
    string    创建时间
  updated_at
    string    修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2022-02-10T12:57:57Z",
  "creator": "moderation",
  "description": "description",
  "hosting_result": {
    "overdue_date": "2022-02-12T12:58:10Z",
    "status": "OVERDUE"
  },
  "id": "1cb462fa11904c73a8a87b4bf730baf9",
  "input": {
    "data": [
      {
        "bucket": "obs-audio-moderation",
        "index": 0,
        "path": "input/audio.aac"
      }
    ],
    "type": "obs"
  },
  "name": "test_audio",
  "output": {
    "hosting": {
      "obs": [
        {
          "bucket": "obs-audio-moderation",
          "path": "output/"
        }
      ]
    }
  },
  "project_id": "44069xxxxxxxxxxxx",
  "service_config": {
    "common": {
      "categories": "porn,politics"
    }
  },
  "service_name": "audio-moderation",
  "service_title": {
    "en": "audio-moderation",
    "zh": "音频审核"
  },
  "service_version": "1.0",
  "state": "SUCCEEDED",
  "updated_at": "2022-02-10T12:58:11Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IVA.0005",
  "error_msg": "The requested resource is NOT found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
