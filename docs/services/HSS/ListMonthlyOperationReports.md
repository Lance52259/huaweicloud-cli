# ListMonthlyOperationReports

查询月度运营报告列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/operational-report/reports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
```

## 请求示例

```bash
hcloud HSS ListMonthlyOperationReports --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].hss_visit_days
    integer    **参数解释**:
    用户访问HSS天数
    **取值范围**:
    最小值0，最大值365
  data_list.[N].workload_beat_rate
    number    **参数解释**:
    某个工作超过的用户百分比（目前只有漏洞或告警，哪个打败的用户占比高，显示哪个）
    **取值范围**:
    最小值0，最大值1
  data_list.[N].user_name
    string    **参数解释**:
    用户名
    **取值范围**:
    字符长度0-128位
  data_list.[N].current_month_start
    integer    **参数解释**:
    当前月初时间戳
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].current_month_end
    integer    **参数解释**:
    当前月末时间戳
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].handled_security_event_num
    integer    **参数解释**:
    处置的安全事件条数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].total_workload_beat_rate
    number    **参数解释**:
    工作量打败的用户百分比
    **取值范围**:
    最小值0，最大值1
  data_list.[N].title
    string    **参数解释**:
     称号
    **取值范围**:
    -vul-fix-master: 补洞大师。
    -vul-fix-expert: 漏洞修复小能手。
    -baseline-handle: 风险配置处置高手。
    -malware-file: 防病毒先锋。
    -ransomware-event: 防勒索达人。
    -web-tamper-event: 网站守卫。
  data_list.[N].report_id
    string    **参数解释**:
    时间字符串
    **取值范围**:
    字符长度0-32位
  data_list.[N].current_month
    integer    **参数解释**:
    当前月份
    **取值范围**:
    最小值1，最大值12
  data_list.[N].work
    string    **参数解释**:
    工作（哪个打败的用户占比高，显示哪个)
    **取值范围**:
    -vul-fix: 漏洞修复
    -baseline-handle: 基线处置
    -event-handle: 处置入侵事件
  data_list.[N].create_time
    integer    **参数解释**:
    报告生成时间戳
    **取值范围**:
    最小值0，最大值9223372036854775807
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值10000
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "create_time": 1756659606563,
      "current_month": 8,
      "current_month_end": 1756655999999,
      "current_month_start": 1753977600000,
      "handled_security_event_num": 2025,
      "hss_visit_days": 31,
      "report_id": "2025-08",
      "title": "malware-file",
      "total_workload_beat_rate": 0.974359,
      "user_name": "scc_hss_g00840938_01",
      "work": "event-handle",
      "workload_beat_rate": 0.99
    }
  ],
  "total_num": 15
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
