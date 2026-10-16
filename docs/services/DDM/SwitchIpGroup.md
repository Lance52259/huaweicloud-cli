# SwitchIpGroup

创建访问控制组

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/groups/{{group_id}}/acls`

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
  --enable_ip_group
    optional    boolean    body    **参数解释**：
    
    是否开启弹性负载均衡ip组。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --group_id
    optional    string    body    **参数解释**：
    
    弹性负载均衡ip组id。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --ip_list.[N].description
    optional    string    body    **参数解释**：
    
    弹性负载均衡描述。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --ip_list.[N].ip
    optional    string    body    **参数解释**：
    
    弹性负载均衡ip。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --name
    optional    string    body    **参数解释**：
    
    弹性负载均衡ip组名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --type
    optional    string    body    **参数解释**：
    
    弹性负载均衡ip组类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud DDM SwitchIpGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM SwitchIpGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enable_ip_group": true,
    "group_id": "value",
    "ip_list": [
      {
        "description": "value",
        "ip": "value"
      }
    ],
    "name": "value",
    "type": "value"
  },
  "path": {
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM SwitchIpGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enable_ipgroup
    boolean    **参数解释**：
    
    是否开启弹性负载均衡ip组。
    
    **参数范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enable_ipgroup": true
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
