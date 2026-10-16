# ListClusterEvents

获取所有集群中告警事件。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/cluster-protect/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    不涉及
  --cluster_id
    optional    string    query    集群ID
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

1. 执行 `hcloud HSS ListClusterEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListClusterEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListClusterEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值10000
  last_update_time
    integer    **参数解释**:
    最近更新时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].action
    string    **参数解释**:
    阻断动作
    **取值范围**:
    字符长度1-32位
  data_list.[N].cluster_name
    string    **参数解释**:
    集群名称
    **取值范围**:
    字符长度1-64位
  data_list.[N].cluster_id
    string    **参数解释**:
    集群Id
    **取值范围**:
    字符长度1-256位
  data_list.[N].event_name
    string    **参数解释**:
    事件名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].event_class_id
    string    **参数解释**:
    事件唯一标识
    **取值范围**:
    字符长度1-128位
  data_list.[N].event_id
    string    **参数解释**:
    事件id
    **取值范围**:
    字符长度1-128位
  data_list.[N].event_type
    integer    **参数解释**:
    事件类型
    **取值范围**:
    最小值1000，最大值30000
  data_list.[N].event_content
    string    **参数解释**:
    事件内容
    **取值范围**:
    字符长度1-128位
  data_list.[N].handle_status
    string    **参数解释**:
    处理状态
    **取值范围**:
    - unhandled：未处理。
    - handled：已处理。
  data_list.[N].create_time
    integer    **参数解释**:
    创建时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].update_time
    integer    **参数解释**:
    更新时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].project_id
    string    **参数解释**:
    项目ID
    **取值范围**:
    字符长度1-128位
  data_list.[N].enterprise_project_id
    string    **参数解释**:
    企业ID
    **取值范围**:
    字符长度1-256位
  data_list.[N].policy_name
    string    **参数解释**:
    策略名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].policy_id
    string    **参数解释**:
    策略ID
    **取值范围**:
    字符长度1-128位
  data_list.[N].resource_info.enforcement_action
    string    **参数解释**:
    执行动作
    **取值范围**:
    字符长度1-256位
  data_list.[N].resource_info.group
    string    **参数解释**:
    组
    **取值范围**:
    字符长度1-256位
  data_list.[N].resource_info.message
    string    **参数解释**:
    信息
    **取值范围**:
    字符长度1-256位
  data_list.[N].resource_info.name
    string    **参数解释**:
    名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].resource_info.namespace
    string    **参数解释**:
    命名空间
    **取值范围**:
    字符长度0-256位
  data_list.[N].resource_info.version
    string    **参数解释**:
    版本
    **取值范围**:
    字符长度0-128位
  data_list.[N].resource_info.kind
    string    **参数解释**:
    资源类型
    **取值范围**:
    字符长度1-64位
  data_list.[N].resource_info.resource_name
    string    **参数解释**:
    资源名称
    **取值范围**:
    字符长度1-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "action": "warn",
      "cluster_id": "44753d6c-415e-11ee-834b-0255ac1001b2",
      "cluster_name": "test",
      "create_time": 1695094500324,
      "enterprise_project_id": "0",
      "event_class_id": "clusterprotect_1001",
      "event_content": "{\"enforcementAction\":\"warn\",\"group\":\"\",\"kind\":\"Pod\",\"name\":\"deny11\",\"namespace\":\"test-lby\",\"version\":\"v1\"}",
      "event_id": "03368dc5-80ae-482f-8fa8-e62d778bb29f",
      "event_name": "test",
      "event_type": 3009,
      "handle_status": "unhandled",
      "policy_id": "4636a2d6-1b8c-44d3-863d-7d881348d32a",
      "policy_name": "lbytest-warn",
      "project_id": "84b5266c14ae489fa6549827f032dc62",
      "resource_info": {
        "enforcement_action": "warn",
        "group": "test",
        "kind": "Pod",
        "message": "hit label a4, vul image nginx can not startup.",
        "name": "deny11",
        "namespace": "test-lby",
        "resource_name": "test",
        "version": "v1"
      },
      "update_time": 1695094500324
    }
  ],
  "last_update_time": 1783648856102,
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
