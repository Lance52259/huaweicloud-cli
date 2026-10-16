# ListAclAccounts

查询ACL账户列表。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/accounts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS ListAclAccounts --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  accounts.[N].account_id
    string    账号ID
  accounts.[N].account_name
    string    账号名
  accounts.[N].account_type
    string    账号类型
  accounts.[N].instance_id
    string    账号所属实例ID
  accounts.[N].status
    string    ACL账号状态
    取值范围：
    - CREATING：账号创建中。
    - AVAILABLE：账号可用。
    - CREATEFAILED：账号创建失败。
    - DELETED：账号已删除。
    - DELETEFAILED：账号删除失败。
    - DELETING：账号删除中。
    - UPDATING：账号更新中。
    - ERROR：账号异常。
  accounts.[N].account_role
    string    账号权限
  accounts.[N].description
    string    账号描述
  accounts.[N].error_code
    string    错误码（暂未使用，赋值为null）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accounts": [
    {
      "account_id": "cb067c67-f08b-4024-af14-f78b58b76a44",
      "account_name": "roUser",
      "account_role": "read",
      "account_type": "normal",
      "description": "这是一个只读账号",
      "error_code": null,
      "instance_id": "10fda556-51c3-4cfa-ab6f-37667428da6e",
      "status": "available"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4964",
  "error_msg": "Failed to query acl list."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
