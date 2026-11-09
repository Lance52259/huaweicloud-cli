# ListTaskSuccessRate

获取指定应用的应用部署成功率。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/tasks/metrics/success-rate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy ListTaskSuccessRate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy ListTaskSuccessRate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_date": "2022-02-03T00:00:00Z",
    "start_date": "2022-02-02T00:00:00Z",
    "task_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy ListTaskSuccessRate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
