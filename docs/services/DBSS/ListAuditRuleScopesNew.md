# ListAuditRuleScopesNew

查询审计范围策略列表

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/audit/{{instance_id}}/rule/scopes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过查询实例列表接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口值为准，字符长度32-64。
    **默认取值**：
    不涉及
  --limit
    optional    string    query    **参数解释**：
    每页查询记录数。
    **约束限制**：
    仅支持大于0的整数
    **取值范围**：
    大于0小于等于1000
    **默认取值**：
    默认值为100
  --offset
    optional    string    query    **参数解释**：
    分页偏移量，从第一条数据偏移offset条数据后开始查询
    **约束限制**：
    仅支持大于等于0的整数
    **取值范围**：
    大于等于0
    **默认取值**：
    默认值为0
```

## 请求示例

```bash
hcloud DBSS ListAuditRuleScopesNew --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scopes.[N].id
    string    审计范围规则ID
  scopes.[N].name
    string    审计范围名称
  scopes.[N].action
    string    审计范围动作
  scopes.[N].status
    string    审计范围规则状态
    - OFF：禁用 
    - ON：启用
  scopes.[N].exception_ips
    string    审计范围例外IP
  scopes.[N].source_ips
    string    审计范围规则源IP
  scopes.[N].source_ports
    string    审计范围源端口
  scopes.[N].db_ids
    string    数据库ID
  scopes.[N].db_names
    string    数据库名称
  scopes.[N].db_users
    string    数据库用户
  scopes.[N].all_audit
    boolean    是否全审计
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "scopes": [
    {
      "action": "",
      "all_audit": true,
      "db_ids": "",
      "db_names": "",
      "db_users": "",
      "exception_ips": "",
      "id": "zX4W2ngBo47GiyUSBuNs",
      "name": "全审计规则",
      "source_ips": "",
      "source_ports": "",
      "status": "ON"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
