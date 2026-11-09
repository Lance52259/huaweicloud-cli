# ShowTaskDetail

根据检查任务ID查询缺陷结果的概要。包括问题概述、问题状态、圈复杂度、代码重复率等。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/tasks/{{task_id}}/defects-summary`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --task_id
    required    string    path    任务ID
```

## 请求示例

```bash
hcloud CodeArtsCheck ShowTaskDetail --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_type": "source",
  "code_line": 156,
  "code_line_total": 20,
  "code_quality": 147.4,
  "comment_lines": 0,
  "comment_ratio": "0",
  "complexity_count": 0,
  "created_at": "2020-02-20 11:21:11",
  "creator_id": "ecadebb5041146cc96f9780f3d905e20",
  "critical_count": 2,
  "cyclomatic_complexity_per_file": "112.0",
  "cyclomatic_complexity_per_method": "84.0",
  "duplicated_blocks": 0,
  "duplicated_lines": 0,
  "duplication_ratio": "0.0%",
  "file_duplication_ratio": "33.3%",
  "git_branch": "master",
  "git_url": "git@codehub.dev****_02201119.git",
  "is_access": 0,
  "issue_count": 3,
  "last_check_time": "2020-02-20 11:37:46",
  "last_exec_time": "2 分 28 秒",
  "major_count": 1,
  "minor_count": 1,
  "risk_coefficient": 23,
  "suggestion_count": 1,
  "task_id": "435b58ecf7f54c45907c1384d01c94a6",
  "task_name": "CSharp_02201119",
  "trigger_type": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
