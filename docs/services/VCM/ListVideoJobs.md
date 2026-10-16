# ListVideoJobs

该API用于查询并显示视频内容审核的作业列表。

- 云服务：VCM（VCM）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/services/video-moderation/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud VCM ListVideoJobs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].id
    string    作业ID。
  tasks.[N].name
    string    作业名称。
  tasks.[N].description
    string    作业描述信息，默认值为空。
  tasks.[N].state
    string    作业状态： - PENDING：等待中 - RECOVERING ：恢复中 - STARTING：启动中 - UPGRADING ：更新中 - CREATE_FAILED：创建失败 - START_FAILED：启动失败 - RUNNING：运行中 - STOPPING：停止中 - STOPPED：已停止 - ABNORMAL：运行异常 - SUCCEEDED：运行成功 - FAILED：运行失败 - DELETING：删除中 - FREEZING ：冻结中 - FROZEN ：已冻结
  tasks.[N].created_at
    string    作业创建时间，格式为ISO8601：YYYY-MM-DDThh:mm:ssZ。
  tasks.[N].updated_at
    string    作业更新时间，格式为ISO8601：YYYY-MM-DDThh:mm:ssZ。
  tasks.[N].input
    object    数据输入列表，默认值为[]。
  tasks.[N].service_config
    object    服务算法配置，字段结构跟服务相关。
  tasks.[N].output
    object    数据输出列表，默认值为[]
  tasks.[N].hosting_result.data
    string    结果文件result.json的具体内容。
  tasks.[N].hosting_result.obs
    object    结果文件所在的OBS桶和result.json文件路径
  tasks.[N].hosting_result.status
    string    result.json文件的状态： - NOT_GENERATED：文件未生成 - AVAILABLE：文件可获取 - EXCEED_IN_SIZE：文件超过最大规格 - OVERDUE：文件过期 - DELETED_MISTAKENLY：文件误删除
  tasks.[N].hosting_result.result_json_overdue_at
    string    result.json文件的过期日期，文件默认保存48小时。
  tasks.[N].service_version
    string    作业对应的服务版本。
  count
    integer    符合查询条件的总条目数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": 1,
  "tasks": [
    {
      "created_at": "2018-06-12T13:00:00Z",
      "description": "description",
      "id": "f18320e61e4c4dc685aa2dfc22a28dc5",
      "input": {
        "data": [
          {
            "bucket": "obs-iva",
            "index": 0,
            "path": "input/demo.mp4"
          }
        ]
      },
      "name": "moderation-task",
      "output": {
        "obs": {
          "bucket": "obs-iva",
          "path": "output/"
        }
      },
      "service_config": {
        "common": {
          "categories": "porn",
          "frame_interval": 5,
          "text_categories": "porn,politics",
          "upload": false,
          "use_ocr": true,
          "use_sis": true
        }
      },
      "service_version": "1.2",
      "state": "RUNNING",
      "updated_at": "2018-06-13T13:00:01Z"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IVA.0007",
  "error_msg": "No permission to access service. Please subscribe first."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
