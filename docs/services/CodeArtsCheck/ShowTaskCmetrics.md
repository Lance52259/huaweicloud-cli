# ShowTaskCmetrics

根据检查任务ID查询cmertrics缺陷概要。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks/{{task_id}}/metrics-summary`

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
hcloud CodeArtsCheck ShowTaskCmetrics --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务id
  task_name
    string    任务名字
  creator_id
    string    创建者id
  git_url
    string    代码仓地址
  git_branch
    string    代码仓分支
  last_check_time
    string    上一次检查时间
  last_exec_time
    string    上次执行时间
  check_type
    string    检查类型
  created_at
    string    创建时间
  metric_info.code_size
    string    代码规模
  metric_info.raw_lines
    string    原始代码行数
  metric_info.methods_total
    string    函数总数
  metric_info.cyclomatic_complexity_total
    string    圈复杂度总数
  metric_info.cyclomatic_complexity_per_method
    string    平均圈复杂度
  metric_info.maximum_cyclomatic_complexity
    string    最大圈复杂度
  metric_info.huge_cyclomatic_complexity_total
    string    超大圈复杂度数
  metric_info.huge_cyclomatic_complexity_ratio
    string    超大圈复杂度比例
  metric_info.cca_cyclomatic_complexity_total
    string    cca圈复杂度总数
  metric_info.cca_cyclomatic_complexity_per_method
    string    cca平均圈复杂度
  metric_info.maximum_cca_cyclomatic_complexity
    string    cca最大圈复杂度
  metric_info.huge_cca_cyclomatic_complexity_total
    string    超大圈复杂度函数总数
  metric_info.cyclomatic_complexity_adequacy
    string    圈复杂度满足度
  metric_info.maximum_depth
    string    最大深度
  metric_info.huge_depth_total
    string    超大深度数
  metric_info.huge_depth_ratio
    string    超大深度占比
  metric_info.method_lines
    string    函数总行数
  metric_info.lines_per_method
    string    函数平均代码行
  metric_info.huge_method_total
    string    超大函数数
  metric_info.huge_method_ratio
    string    超大函数占比
  metric_info.files_total
    string    文件总数
  metric_info.folders_total
    string    目录总数
  metric_info.lines_per_file
    string    文件平均代码行
  metric_info.huge_headerfile_total
    string    超大头文件数
  metric_info.huge_headerfile_ratio
    string    超大头文件占比
  metric_info.huge_non_headerfile_total
    string    超大源文件数
  metric_info.huge_non_headerfile_ratio
    string    超大源文件占比
  metric_info.huge_folder_total
    string    超大目录数
  metric_info.huge_folder_ratio
    string    超大目录占比
  metric_info.file_duplication_total
    string    重复文件数
  metric_info.file_duplication_ratio
    string    文件重复率
  metric_info.non_hfile_duplication_total
    string    重复源文件数
  metric_info.non_hfile_duplication_ratio
    string    源文件重复率
  metric_info.code_duplication_total
    string    代码重复数
  metric_info.code_duplication_ratio
    string    代码重复率
  metric_info.non_hfile_code_duplication_total
    string    源文件代码重复数
  metric_info.non_hfile_code_duplication_ratio
    string    源文件代码重复率
  metric_info.unsafe_functions_total
    string    危险函数总数
  metric_info.unsafe_functions_kloc
    string    危险函数密度
  metric_info.redundant_code_total
    string    冗余代码数
  metric_info.redundant_code_kloc
    string    冗余代码块密度
  metric_info.warning_suppression_total
    string    抑制告警数
  metric_info.warning_suppression_kloc
    string    抑制告警密度
```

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
