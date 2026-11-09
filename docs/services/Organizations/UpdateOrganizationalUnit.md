# UpdateOrganizationalUnit

重命名指定的组织单元。重命名后组织单元ID不变，下属子组织单元和下属账号不变，组织单元绑定的策略不变。此操作只能由组织的管理账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`PATCH /v1/organizations/organizational-units/{{organizational_unit_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --organizational_unit_id
    required    string    path    与组织单元关联的唯一标识符（ID）。
  --name
    required    string    body    要分配给新组织单元的名称。
```

## 请求示例

```bash
hcloud Organizations UpdateOrganizationalUnit --cli-profile=profileName --organizational_unit_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  organizational_unit.id
    string    与组织单元关联的唯一标识符（ID）。
  organizational_unit.urn
    string    组织单元的统一资源名称。
  organizational_unit.name
    string    组织单元的名称。
  organizational_unit.created_at
    string    组织单元的创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "organizational_unit": {
    "created_at": "2022-09-23T07:27:28Z",
    "id": "ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw",
    "name": "autoOU0923152729270Pkgk",
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:ou:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/ou-fi0rv9jbjgc6nifokh65jjo8c24fnujv"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
