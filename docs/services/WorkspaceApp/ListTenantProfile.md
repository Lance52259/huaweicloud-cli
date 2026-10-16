# ListTenantProfile

查询租户信息。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/tenant/profile`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud WorkspaceApp ListTenantProfile --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_id
    string    租户ID 同tenant_id。
  project_name
    string    租户名称。
  tenant_domain_id
    string    租户的域ID。
  service_status
    string    服务状态
    * `active` - 激活
    * `inactive` - 未激活
  open_with_ad
    boolean    是否对接AD。 有AD的情况下，提示租户单会话模式和多会话模式都支持; 在没有AD的情况下，提示租户仅支持VDI单会话模式。
  tenant_domain_name
    string    租户的域名称。
  create_time
    string    租户信息创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2016-03-28T00:00:00Z",
  "open_with_ad": true,
  "project_id": "165454xx5845",
  "project_name": "165454xx5845",
  "service_status": "active",
  "tenant_domain_id": "165454xx5845",
  "tenant_domain_name": "165454xx5845"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
