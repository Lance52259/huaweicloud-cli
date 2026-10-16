# CreateManagedOrganizationalUnit

通过RGC服务在组织下创建OU，创建后的OU在RGC中状态为已注册。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`POST /v1/managed-organization/managed-organizational-units`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    body    要分配给新组织单元的名称。
  --parent_id
    required    string    body    要在其中创建新组织单元的根或组织单元的唯一标识符。
```

## 请求示例

```bash
hcloud RGC CreateManagedOrganizationalUnit --cli-profile=profileName --name=value --parent_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": "2023-11-21T06:51:45.364Z",
  "manage_account_id": "string",
  "organizational_unit_id": "string",
  "organizational_unit_name": "string",
  "organizational_unit_status": "string",
  "organizational_unit_type": "CORE",
  "parent_organizational_unit_id": "string",
  "parent_organizational_unit_name": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
