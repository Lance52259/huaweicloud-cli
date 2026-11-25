# ExportCommonInterface

公共的导出接口

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/export/common/interface`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --export_size
    required    integer    query    **参数解释**:
    导出条数
    **约束限制**:
    不涉及
    **取值范围**:
    取值1-100000
    **默认取值**:
    100000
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
  --export_type
    required    string    body    **参数解释**：
    导出类型
    **约束限制**:
    不涉及
    **取值范围**：
    导出类型，取值为对应的查询接口的接口名。
    - ListAntiVirusResult：病毒扫描结果列表导出。
    - ListAntivirusHandleHistory：病毒扫描历史处置记录列表。
    - ListAiInstances：AI实例记录列表。
    - ListAiSessions：AI会话记录列表。
    - ListAiTraceRiskDetail：AI行为轨迹风险详情列表。
    - ListDefenderPlugins：智能体卫士插件列表。
    - ListEventHandleHistory：告警事件历史处置记录列表。
    
    **默认取值**:
    不涉及
  --condition
    optional    string    body    **参数解释**:
    查询条件信息，把对应的json转化成字符串，举例如下：当export_type=ListAntiVirusResult，传递查询条件为：{"severities":"Critical","handle_status":"unhandled","asset_value":"important"}，查询条件信息可以通过对应的查询接口获取。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-5000位
    **默认取值**:
    不涉及
  --id_list.[N]
    optional    array<string>    body    导出的数据的Id列表, 当id_list有值时，会忽略condition的信息:
    - export_type = ListAiInstances时对应的是agent_id
    - export_type = ListAiSessions时对应的是session_id
    - export_type = ListAiTraceRiskDetail时对应的是规则详情记录id
    - export_type = ListDefenderPlugins时对应的是instance_id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ExportCommonInterface --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ExportCommonInterface --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "condition": "string",
    "export_type": "string",
    "id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "export_size": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ExportCommonInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    导出任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "9e8***4-d26b-426d-a2be-765930242984"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
