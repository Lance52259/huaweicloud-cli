# ListInstanceNode

查询节点信息

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    **参数解释**：            
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    HTAP标准版实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in17，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud GaussDB ListInstanceNode --cli-profile=profileName --project_id=value --X-Language=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  node_list.[N].node_id
    string    **参数解释**：
    HTAP标准版实例节点ID。
    
    **取值范围**：
    
    不涉及。
  node_list.[N].node_name
    string    **参数解释**：
    HTAP标准版实例节点名称。
    
    **取值范围**：
    
    不涉及。
  node_list.[N].role
    string    **参数解释**：
    HTAP标准版实例节点角色。
    
    **取值范围**：
    - fe-leader
    - fe-follower
    - fe-observer
    - be
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "node_list": [
    {
      "node_id": "f1a5641d62f44803ac38ffefed0e4736no07",
      "node_name": "htap-node01",
      "role": "fe-leader"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
