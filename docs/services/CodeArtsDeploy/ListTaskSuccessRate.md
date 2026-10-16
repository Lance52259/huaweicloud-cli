# ListTaskSuccessRate

获取指定应用的应用部署成功率。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/tasks/metrics/success-rate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_date
    required    string    body    部署应用开始时间范围的右边界（包含），格式yyyy-MM-dd 。最大时间范围为1年。
  --start_date
    required    string    body    部署应用开始时间范围的左边界（包含），格式yyyy-MM-dd
  --task_ids.[N]
    required    array<string>    body    任务id列表
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy ListTaskSuccessRate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy ListTaskSuccessRate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_date": "value",
    "start_date": "value",
    "task_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy ListTaskSuccessRate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_id
    string    项目id
  project_name
    string    项目名称
  start_date
    string    部署应用开始时间范围的左边界（包含），格式yyyy-MM-dd
  end_date
    string    部署应用开始时间范围的右边界（包含），格式yyyy-MM-dd 。最大时间范围为1年。
  tasks_success_rate.[N].task_id
    string    任务id
  tasks_success_rate.[N].task_name
    string    应用名称
  tasks_success_rate.[N].success_rate
    string    成功率
  tasks_success_rate.[N].record_count
    integer    部署记录数
  tasks_success_rate.[N].success_record_count
    integer    成功的部署记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "end_date": "2022-10-26",
  "project_id": "89931e210b214b5892ea833712f0f5e0",
  "project_name": "Happy",
  "start_date": "2022-01-01",
  "tasks_success_rate": [
    {
      "record_count": 8,
      "success_rate": "0",
      "success_record_count": 0,
      "task_id": "5bf0a54f36b04ddda7b94470fee39307",
      "task_name": "happy482URL健康测试"
    },
    {
      "record_count": 14,
      "success_rate": "14.29",
      "success_record_count": 2,
      "task_id": "b6d20b703ffe4a04bc68790ddabf6ab7",
      "task_name": "happy486启动停止Tomcat"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
