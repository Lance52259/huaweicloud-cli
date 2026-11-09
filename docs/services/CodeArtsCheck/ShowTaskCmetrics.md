# ShowTaskCmetrics

根据检查任务ID查询cmertrics缺陷概要。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks/{{task_id}}/metrics-summary`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
```

## 请求示例

```bash
hcloud CodeArtsCheck ShowTaskCmetrics --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_type": "source",
  "created_at": "2020-02-20 11:21:11",
  "creator_id": "ecadebb5041146cc96f9780f3d905e20",
  "git_branch": "master",
  "git_url": "git@codehub.dev****_02201119.git",
  "last_check_time": "2020-02-20 11:37:46",
  "last_exec_time": "2020-02-20 11:37:46",
  "metric_info": {
    "cca_cyclomatic_complexity_per_method": "7.25",
    "cca_cyclomatic_complexity_total": "26693.00",
    "code_duplication_ratio": "11782.00",
    "code_duplication_total": "3.28",
    "code_size": "133426.00",
    "cyclomatic_complexity_adequacy": "21.00",
    "cyclomatic_complexity_per_method": "7.43",
    "cyclomatic_complexity_total": "27435.00",
    "file_duplication_ratio": "12300",
    "file_duplication_total": "12300",
    "files_total": "629.00",
    "folders_total": "426.00",
    "huge_cca_cyclomatic_complexity_total": "148.00",
    "huge_cyclomatic_complexity_ratio": "4.13",
    "huge_cyclomatic_complexity_total": "167.00",
    "huge_depth_ratio": "91546.00",
    "huge_depth_total": "8.85",
    "huge_folder_ratio": "12300",
    "huge_folder_total": "12300",
    "huge_headerfile_ratio": "12300",
    "huge_headerfile_total": "12300",
    "huge_method_ratio": "12300",
    "huge_method_total": "12300",
    "huge_non_headerfile_ratio": "12300",
    "huge_non_headerfile_total": "12300",
    "lines_per_file": "12300",
    "lines_per_method": "8.04",
    "maximum_cca_cyclomatic_complexity": "342.00",
    "maximum_cyclomatic_complexity": "346.00",
    "maximum_depth": "333.00",
    "method_lines": "24.91",
    "methods_total": "6840.00",
    "non_hfile_code_duplication_ratio": "11782.00",
    "non_hfile_code_duplication_total": "8.59",
    "non_hfile_duplication_ratio": "12300",
    "non_hfile_duplication_total": "12300",
    "raw_lines": "182082.00",
    "redundant_code_kloc": "674.00",
    "redundant_code_total": "0.00",
    "unsafe_functions_kloc": "0.00",
    "unsafe_functions_total": "17.17",
    "warning_suppression_kloc": "0.45",
    "warning_suppression_total": "17.00"
  },
  "task_id": "435b58ecf7f54c45907c1384d01c94a6",
  "task_name": "CSharp_02201119"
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
