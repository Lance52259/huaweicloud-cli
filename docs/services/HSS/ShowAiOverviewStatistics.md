# ShowAiOverviewStatistics

AI Defender概览统计。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/ai/overview/statistics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --begin_time
    required    integer    query    **参数解释**:
    开始时间，13位毫秒时间戳
    **约束限制**:
    需小于等于end_time
    **取值范围**:
    最小值0，最大值9223372036854775807
    **默认取值**:
    不涉及
  --end_time
    required    integer    query    **参数解释**:
    结束时间，13位毫秒时间戳
    **约束限制**:
    需大于等于begin_time
    **取值范围**:
    最小值0，最大值9223372036854775807
    **默认取值**:
    不涉及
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
  --type
    optional    string    query    **参数解释**:
    查询类型（不传时返回全部数据）
    **约束限制**:
    不涉及
    **取值范围**:
    - alarm：告警数量统计
    - risk：风险数量统计
    - source：智能体防护信息
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ShowAiOverviewStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowAiOverviewStatistics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": 1,
    "end_time": 1,
    "enterprise_project_id": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ShowAiOverviewStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].source
    string    **参数解释**：
    产品类型
    **取值范围**：
    - AgentArts
    - OfficeAce
    - OpenClaw
  data_list.[N].dimension_stats.[N].dimension
    string    **参数解释**:
    防护维度key，取值及含义如下：
    - consistency_detection：意图行为一致性检测
    - command_control：命令执行控制
    - file_access_control：文件访问控制
    - sensitive_info_detection：敏感信息检测
    - role_limit：角色限定（行为轨迹检测不覆盖此维度）
    - openclaw_detectors：记忆投毒防护（OpenClaw专属维度）
    - other：其他类
    
    **取值范围**:
    consistency_detection、command_control、file_access_control、sensitive_info_detection、role_limit、openclaw_detectors、other
  data_list.[N].dimension_stats.[N].alarm_count
    integer    **参数解释**：
    告警数量，type=alarm时返回
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].dimension_stats.[N].risk_count
    integer    **参数解释**：
    风险数量，type=risk时返回，role_limit固定为0
    **取值范围**：
    最小值0，最大值9223372036854775807
  data_list.[N].source_info.total_agents
    integer    **参数解释**：
    智能体总数
    **取值范围**：
    最小值0，最大值2000000
  data_list.[N].source_info.protected_agents
    integer    **参数解释**：
    已防护智能体数量
    **取值范围**：
    最小值0，最大值2000000
  data_list.[N].source_info.unprotected_agents
    integer    **参数解释**：
    未防护智能体数量
    **取值范围**：
    最小值0，最大值2000000
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "dimension_stats": [
        {
          "alarm_count": 80,
          "dimension": "consistency_detection"
        },
        {
          "alarm_count": 30,
          "dimension": "command_control"
        },
        {
          "alarm_count": 20,
          "dimension": "file_access_control"
        },
        {
          "alarm_count": 15,
          "dimension": "sensitive_info_detection"
        },
        {
          "alarm_count": 10,
          "dimension": "role_limit"
        },
        {
          "alarm_count": 5,
          "dimension": "other"
        }
      ],
      "source": "AgentArts"
    },
    {
      "dimension_stats": [
        {
          "alarm_count": 40,
          "dimension": "consistency_detection"
        },
        {
          "alarm_count": 15,
          "dimension": "command_control"
        }
      ],
      "source": "OfficeAce"
    },
    {
      "dimension_stats": [
        {
          "alarm_count": 0,
          "dimension": "consistency_detection"
        },
        {
          "alarm_count": 0,
          "dimension": "openclaw_detectors"
        }
      ],
      "source": "OpenClaw"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
