# ShowDiagnosisTaskDetails

通过报告ID查询诊断报告的详细信息。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/diagnosis/{{report_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --report_id
    required    string    path    诊断报告ID
```

## 请求示例

```bash
hcloud DCS ShowDiagnosisTaskDetails --cli-profile=profileName --project_id=value --report_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  abnormal_item_sum
    integer    诊断结果为异常的诊断项总数
  failed_item_sum
    integer    诊断失败的诊断项总数
  diagnosis_node_report_list.[N].node_ip
    string    节点IP。例如：192.168.0.234:6379
  diagnosis_node_report_list.[N].az_code
    string    节点所在可用区Code
  diagnosis_node_report_list.[N].group_name
    string    节点所在分片的名称
  diagnosis_node_report_list.[N].abnormal_sum
    integer    诊断结果为异常的诊断项总数
  diagnosis_node_report_list.[N].failed_sum
    integer    诊断失败的诊断项总数
  diagnosis_node_report_list.[N].role
    string    节点角色
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].name
    string    诊断维度名称
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].abnormal_num
    integer    诊断结果为异常的诊断项总数
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].failed_num
    integer    诊断失败的诊断项总数
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].name
    string    诊断项名称
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].cause_ids.[N].id
    integer    结论id
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].cause_ids.[N].params.{*}
    string    结论参数
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].impact_ids.[N].id
    integer    结论id
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].impact_ids.[N].params.{*}
    string    结论参数
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].advice_ids.[N].id
    integer    结论id
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].advice_ids.[N].params.{*}
    string    结论参数
  diagnosis_node_report_list.[N].diagnosis_dimension_list.[N].diagnosis_item_list.[N].result
    string    诊断结果
  diagnosis_node_report_list.[N].command_time_taken_list.total_num
    integer    执行命令的总次数
  diagnosis_node_report_list.[N].command_time_taken_list.total_usec_sum
    number    执行命令的总耗时
  diagnosis_node_report_list.[N].command_time_taken_list.result
    string    命令耗时统计结果
  diagnosis_node_report_list.[N].command_time_taken_list.command_list.[N].calls_sum
    integer    调用次数
  diagnosis_node_report_list.[N].command_time_taken_list.command_list.[N].usec_sum
    number    耗时总数
  diagnosis_node_report_list.[N].command_time_taken_list.command_list.[N].command_name
    string    命令名称
  diagnosis_node_report_list.[N].command_time_taken_list.command_list.[N].per_usec
    string    耗时占比
  diagnosis_node_report_list.[N].command_time_taken_list.command_list.[N].average_usec
    number    每次调用平均耗时
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
