# ListSqlExcuteNodes

根据实例ID查询慢SQL节点信息。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/slow-sql-execute-node`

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
  --action
    required    string    body    **参数解释**:
    类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    - slow
    
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListSqlExcuteNodes --cli-profile=profileName --project_id=value --instance_id=value --action=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  nodes.[N].node_id
    string    **参数解释**:
    节点ID。
    **取值范围**:
    不涉及。
  nodes.[N].node_name
    string    **参数解释**:
    节点名称。
    **取值范围**:
    不涉及。
  nodes.[N].role
    string    **参数解释**:
    节点角色。
    **取值范围**:
    - master：主节点。
    - slave：备节点。
    - secondary：日志节点。
    - readreplica：只读节点。
  nodes.[N].instance_id
    string    **参数解释**:
    实例ID。
    **取值范围**:
    不涉及。
  nodes.[N].component_type
    string    **参数解释**:
    组件类型。
    **取值范围**:
    - CN：CN组件。
    - DN：DN组件。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "nodes": [
    {
      "component_type": "CN",
      "instance_id": "d04686c6baae4f65a742771186f47b7ain14",
      "node_id": "0d9ca6ce53ef4c158aab7084e9885108no14",
      "node_name": "gauss-xhy_gaussdbv5_hcs2-0_0",
      "role": "master"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
