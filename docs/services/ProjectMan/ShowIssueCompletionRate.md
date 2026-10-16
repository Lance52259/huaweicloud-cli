# ShowIssueCompletionRate

获取工作项的完成率

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/issue-completion-rate`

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
hcloud ProjectMan ShowIssueCompletionRate --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  issue_completion_rates.[N].issue_status.closed_num
    integer    已关闭的工作项
  issue_completion_rates.[N].issue_status.new_num
    integer    新建的工作项
  issue_completion_rates.[N].issue_status.process_num
    integer    进行中的工作项数目
  issue_completion_rates.[N].issue_status.rejected_num
    integer    已经拒绝的工作项
  issue_completion_rates.[N].issue_status.solved_num
    integer    已经解决的工作项
  issue_completion_rates.[N].issue_status.test_num
    integer    测试中的工作项
  issue_completion_rates.[N].tracker_id
    integer    工作项类型id,1需求,2任务/Task,3缺陷/Bug,5Epic,6Feature,7Story
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"issue_completion_rates\": [\n    {\n      \"issue_status\": {\n        \"closed_num\": 0,\n        \"new_num\": 0,\n        \"process_num\": 0,\n        \"rejected_num\": 0,\n        \"solved_num\": 0,\n        \"test_num\": 0\n      },\n      \"tracker_id\": 3\n    }\n  ],\n  \"total\": 2\n}"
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
