# ShowProjectSummaryV4

获取项目概览

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/summary`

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
hcloud ProjectMan ShowProjectSummaryV4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bug_statistics.[N].critical_num
    integer    重要程度为关键的缺陷数
  bug_statistics.[N].defect_index
    number    DI
  bug_statistics.[N].module
    string    模块
  bug_statistics.[N].normal_num
    integer    重要程度为一般的缺陷数
  bug_statistics.[N].serious_num
    integer    重要程度为严重的缺陷数
  bug_statistics.[N].tip_num
    integer    重要程度为提示的缺陷数
  bug_statistics.[N].total
    integer    总数
  demand_statistics.[N].closed_num
    integer    已关闭数量
  demand_statistics.[N].module
    string    模块
  demand_statistics.[N].new_num
    integer    新建的数量
  demand_statistics.[N].process_num
    integer    开发中的数量
  demand_statistics.[N].rejected_num
    integer    已拒绝数量
  demand_statistics.[N].solved_num
    integer    已解决数量
  demand_statistics.[N].test_num
    integer    测试中的数量
  demand_statistics.[N].total
    integer    总数
  issue_completion_rates.[N].issue_status.closed_num
    integer    已关闭数量
  issue_completion_rates.[N].issue_status.new_num
    integer    新建的数量
  issue_completion_rates.[N].issue_status.process_num
    integer    开发中的数量
  issue_completion_rates.[N].issue_status.rejected_num
    integer    已拒绝数量
  issue_completion_rates.[N].issue_status.solved_num
    integer    已解决数量
  issue_completion_rates.[N].issue_status.test_num
    integer    测试中的数量
  issue_completion_rates.[N].tracker_id
    integer    工作项类型,2任务/Task,3缺陷/Bug,5Epic,6Feature,7Story
  project_id
    string    项目id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"bug_statistics\": [\n    {\n      \"critical_num\": 0,\n      \"defect_index\": 1,\n      \"module\": \"统计分数\",\n      \"normal_num\": 1,\n      \"serious_num\": 0,\n      \"tip_num\": 0,\n      \"total\": 1\n    }\n  ],\n  \"demand_statistics\": [\n    {\n      \"closed_num\": 1,\n      \"module\": \"计费\",\n      \"new_num\": 1,\n      \"process_num\": 1,\n      \"rejected_num\": 1,\n      \"solved_num\": 1,\n      \"test_num\": 1,\n      \"total\": 1\n    }\n  ],\n  \"issue_completion_rates\": [\n    {\n      \"issue_status\": {\n        \"closed_num\": 1,\n        \"new_num\": 1,\n        \"process_num\": 1,\n        \"rejected_num\": 1,\n        \"solved_num\": 1,\n        \"test_num\": 1\n      },\n      \"tracker_id\": 0\n    }\n  ],\n  \"project_id\": \"526cefde62004de2b62b5e8dd2c2b3af\"\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
