# ShowDataJob

获取数据作业详细信息

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/data-jobs/{{data_job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data_job_id
    required    string    path    数据作业id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
```

## 请求示例

```bash
hcloud eiHealth ShowDataJob/v1 --cli-profile=profileName --project_id=value --data_job_id=value --eihealth_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  complete_data.[N]
    array<string>    已完成的数据列表
  running_data.[N]
    array<string>    正在执行的数据列表
  creator
    string    数据作业创建者
  source_project_id
    string    非本项目操作场景下源项目名称
  source_project_name
    string    非本项目操作场景下源项目名称
  id
    string    数据作业ID
  name
    string    数据作业名称
  sources.[N]
    array<string>    数据列表
  create_time
    string    数据作业创建时间
  end_time
    string    数据作业结束时间
  status
    string    数据作业状态
  destinations.[N]
    array<string>    数据列表
  type
    string    数据作业类型
  failed_reason
    string    数据作业失败原因
  additions
    string    附加信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "complete_data": [
    "demo"
  ],
  "create_time": "2021-04-21T09:30:37Z",
  "creator": "creator",
  "destinations": [
    "demo"
  ],
  "end_time": "2021-04-21T09:30:37Z",
  "failed_reason": "failed reason",
  "id": "94116a6b-1945-4581-b64c-2cea712988ab",
  "name": "DataDelete-20210421093037",
  "running_data": [
    "demo"
  ],
  "source_project_id": "fce1376b-72f9-4d15-9f95-9b533cb988ab",
  "source_project_name": "source-project",
  "sources": [
    "demo"
  ],
  "status": "SUCCEED",
  "type": "DELETE_DATA"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
