# DeleteAclAccount

删除所创建的ACL普通账号

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/instances/{{instance_id}}/accounts/{{account_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --account_id
    required    string    path    ACL账号ID。
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS DeleteAclAccount --cli-profile=profileName --project_id=value --account_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4961",
  "error_msg": "Acl account request param invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
