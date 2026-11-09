# ShowProjectDataDashboard

查询质量报告看板统计信息

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/data-dashboard/overview`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --branch_id
    optional    string    body    分支id,(plan_id和branch_id不能同时为空，优先取plan_id)
  --fixed_version_id
    optional    string    body    筛选迭代ID(查询未设置传入-2)
  --module_id
    optional    string    body    模块ID(查询未设置传入-2)
  --plan_id
    optional    string    body    测试计划id,(plan_id和branch_id不能同时为空，优先取plan_id)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowProjectDataDashboard --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowProjectDataDashboard --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "branch_id": "a9bc2631ad1fe7b",
    "fixed_version_id": "752017,755187,752015,752016,-2",
    "module_id": "26016459,26016413,2601641,-2",
    "plan_id": "0001719bab7a4b1"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ShowProjectDataDashboard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  defect.total
    integer    缺陷数
  defect.not_solved
    integer    未关闭缺陷数
  defect.severity_number_list.[N].name
    string    名称
  defect.severity_number_list.[N].value
    integer    值
  case_pass_rate.pass_rate
    string    用例通过率
  case_pass_rate.result_number_list.[N].name
    string    名称
  case_pass_rate.result_number_list.[N].value
    integer    值
  case_completion_rate.total
    integer    总用例数
  case_completion_rate.completion_rate
    string    用例完成率
  case_completion_rate.status_number_list.[N].name
    string    名称
  case_completion_rate.status_number_list.[N].value
    integer    值
  project_type
    string    项目类型
  issue_cover_rate.epic.testing
    integer    统计测试中的需求
  issue_cover_rate.epic.finished
    integer    统计已完成的需求
  issue_cover_rate.epic.not_tested
    integer    统计未测试的需求
  issue_cover_rate.epic.total_number
    integer    计算需求总数
  issue_cover_rate.epic.cover_rate
    string    需求覆盖率
  issue_cover_rate.feature.testing
    integer    统计测试中的需求
  issue_cover_rate.feature.finished
    integer    统计已完成的需求
  issue_cover_rate.feature.not_tested
    integer    统计未测试的需求
  issue_cover_rate.feature.total_number
    integer    计算需求总数
  issue_cover_rate.feature.cover_rate
    string    需求覆盖率
  issue_cover_rate.story.testing
    integer    统计测试中的需求
  issue_cover_rate.story.finished
    integer    统计已完成的需求
  issue_cover_rate.story.not_tested
    integer    统计未测试的需求
  issue_cover_rate.story.total_number
    integer    计算需求总数
  issue_cover_rate.story.cover_rate
    string    需求覆盖率
  issue_cover_rate.summary.testing
    integer    统计测试中的需求
  issue_cover_rate.summary.finished
    integer    统计已完成的需求
  issue_cover_rate.summary.not_tested
    integer    统计未测试的需求
  issue_cover_rate.summary.total_number
    integer    计算需求总数
  issue_cover_rate.summary.cover_rate
    string    需求覆盖率
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"defect\": {\n        \"total\": 3,\n        \"not_solved\": 3,\n        \"severity_number_list\": [\n            {\n                \"name\": \"提示\",\n                \"value\": 3\n            }\n        ]\n    },\n    \"case_pass_rate\": {\n        \"pass_rate\": \"99.5%\",\n        \"result_number_list\": [\n            {\n                \"name\": \"成功\",\n                \"value\": 3000\n            },\n            {\n                \"name\": \"未执行\",\n                \"value\": 15\n            }\n        ]\n    },\n    \"project_type\": \"ipd\",\n    \"issue_cover_rate\": {\n        \"epic\": { // epic仅在scrum项目返回\n            \"testing\": 0,\n            \"finished\": 0,\n            \"not_tested\": 1,\n            \"total_number\": 1,\n            \"cover_rate\": \"0.0%\"\n        }\n        \"feature\": { // feature仅在scrum项目返回\n            \"testing\": 0,\n            \"finished\": 0,\n            \"not_tested\": 1,\n            \"total_number\": 1,\n            \"cover_rate\": \"0.0%\"\n        }\n        \"story\": { // story仅在scrum项目返回\n            \"testing\": 0,\n            \"finished\": 0,\n            \"not_tested\": 1,\n            \"total_number\": 1,\n            \"cover_rate\": \"0.0%\"\n        },\n        \"summary\": { // summary仅在非scrum项目返回\n            \"testing\": 0,\n            \"finished\": 0,\n            \"not_tested\": 17,\n            \"total_number\": 17,\n            \"cover_rate\": \"0.0%\"\n        }\n    }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
