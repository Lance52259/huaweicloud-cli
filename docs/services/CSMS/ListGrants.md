# ListGrants

授权列表

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/csms/grants`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    query    资源ID
```

## 请求示例

```bash
hcloud CSMS ListGrants --cli-profile=profileName --project_id=value --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    授权id，授权给个人时存在
  data.name
    string    授权name
  data.type
    string    授权类型（SECRET，GROUP）
  data.grantee_user.[N].user_id
    string    资源ID
  data.grantee_user.[N].user_name
    string    名称
  data.grantee_user.[N].create_time
    integer    创建时间
  data.grantee_user.[N].validity_time
    integer    有效时间
  data.create_time
    integer    创建时间
  data.update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "create_time": "2022-11-09 16:37:24",
    "grantee_user": [
      {
        "create_time": "2022-11-09 16:37:24",
        "user_id": "111",
        "user_name": "null",
        "validity_time": null
      }
    ],
    "id": "43d643d2-95ec-4b0f-8020-a84f3ce931cc",
    "update_time": "2022-11-09 16:37:24"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
