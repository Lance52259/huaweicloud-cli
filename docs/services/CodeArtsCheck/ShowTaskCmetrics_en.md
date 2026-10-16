# ShowTaskCmetrics

Query the cmertrics defect summary based on the check task ID.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v2/{{project_id}}/tasks/{{task_id}}/metrics-summary`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID
```

## Examples

```bash
hcloud CodeArtsCheck ShowTaskCmetrics --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID.
  task_name
    string    Indicates the task name.
  creator_id
    string    Creator ID.
  git_url
    string    Code Repository Address
  git_branch
    string    Code Repository Branch
  last_check_time
    string    Last Check Time
  last_exec_time
    string    Last Executed
  check_type
    string    Check type.
  created_at
    string    Created
  metric_info.code_size
    string    Code size
  metric_info.raw_lines
    string    Total Lines
  metric_info.methods_total
    string    Total number of functions
  metric_info.cyclomatic_complexity_total
    string    Total Cyclomatic Complexity
  metric_info.cyclomatic_complexity_per_method
    string    Average cyclomatic complexity: ≤ 5
  metric_info.maximum_cyclomatic_complexity
    string    Maximum Cyclomatic Complexity
  metric_info.huge_cyclomatic_complexity_total
    string    Complexity of Ultra-Large Circles
  metric_info.huge_cyclomatic_complexity_ratio
    string    Ratio of ultra-large cyclomatic complexity
  metric_info.cca_cyclomatic_complexity_total
    string    Total number of cca cyclomatic complexity
  metric_info.cca_cyclomatic_complexity_per_method
    string    cca average cyclomatic complexity
  metric_info.maximum_cca_cyclomatic_complexity
    string    Maximum Cyclomatic Complexity of cca
  metric_info.huge_cca_cyclomatic_complexity_total
    string    Total Number of Functions with Ultra-Large Cyclomatic Complexity
  metric_info.cyclomatic_complexity_adequacy
    string    Cyclomatic Complexity Satisfaction
  metric_info.maximum_depth
    string    Maximum depth
  metric_info.huge_depth_total
    string    Number of ultra-large depths
  metric_info.huge_depth_ratio
    string    Percentage of Ultra-Large Depth
  metric_info.method_lines
    string    Total number of rows in a function
  metric_info.lines_per_method
    string    Average Code Lines of a Function
  metric_info.huge_method_total
    string    Number of oversized functions
  metric_info.huge_method_ratio
    string    Percentage of ultra-large functions
  metric_info.files_total
    string    Total Files
  metric_info.folders_total
    string    Total number of directories
  metric_info.lines_per_file
    string    Average Lines of Code in a File
  metric_info.huge_headerfile_total
    string    Number of oversized header files
  metric_info.huge_headerfile_ratio
    string    Percentage of Oversized Header Files
  metric_info.huge_non_headerfile_total
    string    Number of oversized source files
  metric_info.huge_non_headerfile_ratio
    string    Percentage of Oversized Source Files
  metric_info.huge_folder_total
    string    Number of ultra-large directories
  metric_info.huge_folder_ratio
    string    Percentage of Ultra-Large Directories
  metric_info.file_duplication_total
    string    Number of duplicate files
  metric_info.file_duplication_ratio
    string    File repetition rate
  metric_info.non_hfile_duplication_total
    string    Number of duplicate source files
  metric_info.non_hfile_duplication_ratio
    string    Source File Repetition Rate
  metric_info.code_duplication_total
    string    Number of repeated codes
  metric_info.code_duplication_ratio
    string    Duplication Rate
  metric_info.non_hfile_code_duplication_total
    string    Number of duplicate source file codes.
  metric_info.non_hfile_code_duplication_ratio
    string    Source File Code Repetition Rate
  metric_info.unsafe_functions_total
    string    Total Number of Dangerous Functions
  metric_info.unsafe_functions_kloc
    string    Density of Dangerous Functions
  metric_info.redundant_code_total
    string    Number of redundant codes
  metric_info.redundant_code_kloc
    string    Density of redundant code blocks
  metric_info.warning_suppression_total
    string    Number of suppressed alarms
  metric_info.warning_suppression_kloc
    string    Suppressed Alarm Density
```

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 400)

```json
{
  "error_code": "CC.00000000",
  "error_msg": "The network is busy. Please try again later."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CC.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
