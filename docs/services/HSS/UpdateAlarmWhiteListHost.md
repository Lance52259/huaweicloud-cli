# UpdateAlarmWhiteListHost

编辑告警白名单主机相关信息

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/event/white-list/alarm`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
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
  --rule_id
    required    string    body    **参数解释**：
    规则ID
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-36位
    **默认取值**：
    不涉及
  --agent_ids.[N]
    optional    array<string>    body    agentID
  --instance_ids.[N]
    optional    array<string>    body    实例ID
  --scope
    optional    boolean    body    **参数解释**:
    是否选择所有主机
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是
    - false：否
    **默认取值**:
    false
```

## 请求示例

1. 执行 `hcloud HSS UpdateAlarmWhiteListHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS UpdateAlarmWhiteListHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agent_ids": [
      {}
    ],
    "instance_ids": [
      {}
    ],
    "rule_id": "value",
    "scope": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS UpdateAlarmWhiteListHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
