# ShowVulScanTaskStatistics

查询漏洞扫描任务的统计数据，包含扫描任务总次数、进行中任务次数和最后一次扫描任务详情。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/scan/task/statistics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
```

## 请求示例

```bash
hcloud HSS ShowVulScanTaskStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scan_task_count
    integer    **参数解释**:
    漏洞扫描任务总次数
    **取值范围**:
    最小值0，最大值2147483647
  running_scan_task_count
    integer    **参数解释**:
    进行中的漏洞扫描任务次数
    **取值范围**:
    最小值0，最大值2147483647
  last_scan_task.id
    string    **参数解释**:
    任务ID
    **取值范围**:
    字符长度1-128位
  last_scan_task.scan_type
    string    **参数解释**:
    扫描任务类型
    **取值范围**:
    - manual：手动扫描
    - automatic：自动扫描
  last_scan_task.status
    string    **参数解释**:
    任务状态
    **取值范围**:
    - finished：已完成
    - running：运行中
    - failed：失败
  last_scan_task.start_time
    integer    **参数解释**:
    任务开始时间，Unix时间戳格式，单位为毫秒
    **取值范围**:
    最小值0，最大值9223372036854775807
  last_scan_task.end_time
    integer    **参数解释**:
    任务结束时间，Unix时间戳格式，单位为毫秒
    **取值范围**:
    最小值0，最大值9223372036854775807
  last_scan_task.scan_vul_types.[N]
    array<string>    **参数解释**:
    扫描的漏洞类型列表
    **取值范围**:
    0-100个漏洞类型
  last_scan_task.scanning_host_num
    integer    **参数解释**:
    扫描中的主机数，Serverless场景下为POD实例数
    **取值范围**:
    最小值0，最大值2147483647
  last_scan_task.success_host_num
    integer    **参数解释**:
    扫描成功的主机数，Serverless场景下为POD实例数
    **取值范围**:
    最小值0，最大值2147483647
  last_scan_task.risky_host_num.urgent_vul
    integer    **参数解释**:
    应急漏洞影响的主机数
    **取值范围**:
    最小值0，最大值2147483647
  last_scan_task.failed_host_num
    integer    **参数解释**:
    扫描失败的主机数，Serverless场景下为POD实例数
    **取值范围**:
    最小值0，最大值2147483647
  last_scan_task.estimated_time
    integer    **参数解释**:
    预计还需要多长时间，单位为秒
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "last_scan_task": {
    "end_time": 1730884018578,
    "estimated_time": 0,
    "failed_host_num": 0,
    "id": "scan-task-001",
    "risky_host_num": {
      "urgent_vul": 2
    },
    "scan_type": "manual",
    "scan_vul_types": [
      "linux",
      "windows"
    ],
    "scanning_host_num": 0,
    "start_time": 1730880418578,
    "status": "finished",
    "success_host_num": 5
  },
  "running_scan_task_count": 1,
  "scan_task_count": 5
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
