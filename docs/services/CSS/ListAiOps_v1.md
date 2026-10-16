# ListAiOps

CSS服务提供智能运维功能，支持检测集群潜在风险。检测任务完成后，可以查看集群存在的风险项详情，根据风险建议及时处理集群存在的风险。此接口用于获取智能运维任务列表及详情。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/ai-ops`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    指定查询的集群ID。获取方法请参见[获取集群ID](css_03_0101.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    集群ID。
    **默认取值**：
    不涉及
  --limit
    optional    integer    query    **参数解释**：
    分页参数，列表当前分页的数量限制。默认值为10，即一次查询10个任务信息。
    **约束限制**：
    不涉及
    **取值范围**：
    1-1000
    **默认取值**：
    10
  --offset
    optional    integer    query    **参数解释**：
    偏移量，表示从偏移量后面的计数开始查询。
    **约束限制**：
    不涉及
    **取值范围**：
    0-1000
    **默认取值**：
    0
  --report
    optional    string    query    **参数解释**：
    获取当前最新一份报告或历史报告
    **约束限制**：
    不涉及
    **取值范围**：
    - current   仅获取当前最新一次检测报告
    - history   仅获取当前历史检测报告
    
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CSS ListAiOps/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS ListAiOps/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "report": "value"
  }
}
```

```bash
hcloud CSS ListAiOps/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  aiops_list.[N].id
    string    **参数解释**：
    集群风险检测任务ID。
    **取值范围**：
    不涉及
  aiops_list.[N].check_type
    string    **参数解释**：
    检测范围
    **取值范围**：
    - full_detection：全量检测
    - unavailability_detection：集群不可用检测
    - partial_detection：部分检测
  aiops_list.[N].trigger_type
    string    **参数解释**：
    触发类型
    **取值范围**：
    - manual：手动
    - auto：自动
  aiops_list.[N].name
    string    **参数解释**：
    集群风险检测任务名称。
    **取值范围**：
    不涉及
  aiops_list.[N].desc
    string    **参数解释**：
    集群风险检测任务描述。
    **取值范围**：
    不涉及
  aiops_list.[N].status
    integer    **参数解释**：
    任务执行状态。
    **取值范围**：
    - 150：未开启。
    - 200：已开启。
    - 300：已发送。
  aiops_list.[N].create_time
    string    **参数解释**：
    集群风险检测任务创建时间。
    **取值范围**：
    格式：Unix时间戳格式。
  aiops_list.[N].summary.highRisk
    integer    **参数解释**：
    集群风险概要。
    **取值范围**：
    不涉及
  aiops_list.[N].summary.mediumRisk
    integer    **参数解释**：
    集群风险检测项判定为中风险的数量。
    **取值范围**：
    0-100
  aiops_list.[N].summary.normal
    integer    **参数解释：
    集群风险检测项判定为正常项的数量。
    **取值范围**：
    0-100
  aiops_list.[N].summary.suggestion
    integer    **参数解释**：
    集群风险检测项判定为提示项的数量。
    **取值范围**：
    0-100
  aiops_list.[N].task_risks.[N].id
    string    **参数解释**：
    检测项ID
    **取值范围**：
    不涉及
  aiops_list.[N].task_risks.[N].name
    string    **参数解释**：
    检测项名称
    **取值范围**：
    不涉及
  aiops_list.[N].task_risks.[N].desc
    string    **参数解释**：
    检测项说明
    **取值范围**：
    不涉及
  aiops_list.[N].task_risks.[N].level
    string    **参数解释**：
    检测结果风险等级
    **取值范围**：
    不涉及
  aiops_list.[N].task_risks.[N].result
    string    **参数解释**：
    检测结果
    **取值范围**：
    不涉及
  aiops_list.[N].task_risks.[N].suggestion
    string    **参数解释**：
    检测建议
    **取值范围**：
    不涉及
  total_size
    integer    **参数解释**：
    集群智能诊断任务总数。
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "check_type": "full_detection",
    "create_time": 1763365380723,
    "id": "0f896cea-c56a-4235-8cf2-69018229c903",
    "name": "aiops-1763365380724",
    "status": 200,
    "summary": {
      "highRisk": 0,
      "mediumRisk": 0,
      "normal": 1,
      "suggestion": 0
    },
    "task_risks": [
      {
        "desc": "desc",
        "id": "nodeDiskCheck",
        "level": "normal",
        "name": "name",
        "result": "result",
        "suggestion": "suggestion"
      }
    ],
    "trigger_type": "manual"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
