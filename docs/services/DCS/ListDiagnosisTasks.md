# ListDiagnosisTasks

查询指定缓存实例诊断任务列表。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/diagnosis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --limit
    optional    integer    query    每页显示条数，最小值为1，最大值为1000，若不设置该参数，则为10。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0。
```

## 请求示例

```bash
hcloud DCS ListDiagnosisTasks --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  diagnosis_report_list.[N].report_id
    string    诊断报告ID
  diagnosis_report_list.[N].status
    string    诊断任务状态
  diagnosis_report_list.[N].begin_time
    string    诊断时间段的开始时间。格式为：2017-03-31T12:24:46.297Z
  diagnosis_report_list.[N].end_time
    string    诊断时间段的结束时间。格式为：2017-03-31T12:24:46.297Z
  diagnosis_report_list.[N].created_at
    string    诊断报告创建时间
  diagnosis_report_list.[N].node_num
    integer    参与诊断的节点个数
  diagnosis_report_list.[N].abnormal_item_sum
    integer    诊断结果为异常的诊断项总数
  diagnosis_report_list.[N].failed_item_sum
    integer    诊断失败的诊断项总数
  total_num
    integer    诊断报告总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
