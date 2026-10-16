# ListDatabaseVolumeSummary

查询数据盘空间概况。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/database-volume-summary`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListDatabaseVolumeSummary --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_disk_capacity
    string    **参数解释**:
    数据盘总量。
    **取值范围**:
    不涉及。
  data_disk_usage
    string    **参数解释**:
    数据盘使用量。
    **取值范围**:
    不涉及。
  space_usage_growth_per_day
    string    **参数解释**:
    空间使用日均增长量。
    **取值范围**:
    不涉及。
  estimated_remaining_days
    string    **参数解释**:
    预计可用天数。
    **取值范围**:
    不涉及。
  cn_components.[N].node_name
    string    **参数解释**:
    节点名称。
    **取值范围**:
    不涉及。
  cn_components.[N].node_id
    string    **参数解释**:
    节点ID。
    **取值范围**:
    不涉及。
  cn_components.[N].component_id
    string    **参数解释**:
    组件ID。
    **取值范围**:
    不涉及。
  dn_components.[N].node_name
    string    **参数解释**:
    节点名称。
    **取值范围**:
    不涉及。
  dn_components.[N].node_id
    string    **参数解释**:
    节点ID。
    **取值范围**:
    不涉及。
  dn_components.[N].component_id
    string    **参数解释**:
    组件ID。
    **取值范围**:
    不涉及。
  dn_components.[N].role
    string    **参数解释**:
    组件角色。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cn_components": [],
  "data_disk_capacity": "40",
  "data_disk_usage": "3.32",
  "dn_components": [
    {
      "component_id": "dn_6002",
      "node_id": "21f7817280ba4cd2808324ba281861ccno14",
      "node_name": "gauss-13c7_root_1",
      "role": "slave"
    },
    {
      "component_id": "dn_6003",
      "node_id": "9de98982ab7c4800b1a37f302f767b22no14",
      "node_name": "gauss-13c7_root_2",
      "role": "slave"
    },
    {
      "component_id": "dn_6004",
      "node_id": "0d0d131af1254f7d8ccf2d407728189fno14",
      "node_name": "gauss-13c7_readonly_4",
      "role": "slave"
    },
    {
      "component_id": "dn_6001",
      "node_id": "e0bae32b6bce4ae4bc6444042edee55fno14",
      "node_name": "gauss-13c7_root_0",
      "role": "master"
    }
  ],
  "estimated_remaining_days": "72.29",
  "space_usage_growth_per_day": "0.5074"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
