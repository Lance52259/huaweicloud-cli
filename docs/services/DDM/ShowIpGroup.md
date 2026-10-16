# ShowIpGroup

查询访问控制组

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/groups/{{group_id}}/acls`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    **参数解释**：
    
    组ID，此参数是组的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成。
    
    **默认取值**：
    
    不涉及。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in09，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud DDM ShowIpGroup --cli-profile=profileName --project_id=value --group_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **参数范围**：
    
    只能由英文字母、数字组成，后缀为in09，长度为36个字符。
  group_id
    string    **参数解释**：
    
    组ID。此参数是参数组的唯一标识。
    
    **参数范围**：
    
    只能由英文字母、数字组成。
  enable_ipgroup
    boolean    **参数解释**：
    
    是否开启弹性负载均衡ip组。
    
    **参数范围**：
    
    只能由英文字母、数字组成。
  type
    string    **参数解释**：
    
    弹性负载均衡ip组类型。
    
    **参数范围**：
    
    只能由英文字母、数字组成。
  ipgroup
    object    **参数解释**：
    
    ip组信息。
    
    **参数范围**：
    
    只能由英文字母、数字组成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enable_ipgroup": false,
  "group_id": "77008e39f0xxxxxxxxxx85565a7bdf60gr09",
  "instance_id": "b7eabbbc6bxxxxxxxxxxadfffa99a7c2in09",
  "ipgroup": {
    "created_at": "2026-01-18T08:22:49Z",
    "id": "334bd570-xxxx-xxxx-xxxx-0b4724550049",
    "ip_list": [],
    "name": "",
    "updated_at": "2026-01-18T08:22:49Z"
  },
  "type": "black"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
