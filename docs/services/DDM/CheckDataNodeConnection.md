# CheckDataNodeConnection

rds连通性检查V3

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/rds/connection`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in09，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --infos.[N].endpoint
    required    string    body    **参数解释**：
    
    内网地址以及端口号。
    
    格式为xx.xx.xx.xx:xx。
    
    **约束限制**：
    
    不涉及
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --infos.[N].password
    required    string    body    **参数解释**：
    
    数据节点的账号密码。
    
    **约束限制**：
    
    不涉及
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --infos.[N].rds_instance_id
    required    string    body    **参数解释**：
    
    rds实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in01，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --infos.[N].username
    required    string    body    **参数解释**：
    
    数据节点的账号名称。
    
    **约束限制**：
    
    不涉及
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud DDM CheckDataNodeConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM CheckDataNodeConnection --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "infos": [
      {
        "endpoint": "value",
        "password": "value",
        "rds_instance_id": "value",
        "username": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM CheckDataNodeConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rds_check_infos.[N].rds_instance_id
    string    **参数解释**：
    
    rds实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in01，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  rds_check_infos.[N].success
    string    success
  rds_check_infos.[N].error_code
    string    **参数解释**：
    
    错误码。
    
    **参数范围**：
    
    不涉及。
  rds_check_infos.[N].error_message
    string    **参数解释**：
    
    错误信息。
    
    **参数范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rds_check_info": [
    {
      "error_code": null,
      "error_message": null,
      "rds_instance_id": "b3110ddff4xxxxxxxxxx7f2b752cd2a70in01",
      "success": "true"
    }
  ]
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
