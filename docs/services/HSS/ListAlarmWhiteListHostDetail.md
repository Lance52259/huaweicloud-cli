# ListAlarmWhiteListHostDetail

查询告警白名单生详情

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/event/white-list/rule/detail`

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
  --rule_id
    required    string    query    **参数解释**：
    规则ID
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-36位
    **默认取值**：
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
```

## 请求示例

```bash
hcloud HSS ListAlarmWhiteListHostDetail --cli-profile=profileName --project_id=value --rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rule_id
    string    **参数解释**：
    规则ID
    **取值范围**：
    字符长度1-36位
  scope
    boolean    **参数解释**:
    是否选择所有主机
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是
    - false：否
    **默认取值**:
    false
  agent_ids.[N]
    array<string>    agentID
  instance_ids.[N]
    array<string>    实例ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_ids": [
    "bdcb6303b37c61342792f186e38d580b4b073e0024864019eaf982f30c9384db"
  ],
  "instance_ids": [
    "bdcb63030c9384db"
  ],
  "rule_id": "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6",
  "scope": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
