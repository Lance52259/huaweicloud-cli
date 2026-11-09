# DisablePolicyType

禁用根中的策略类型。只有在根中启用了特定类型的策略，才能将该类型的策略绑定到根中的实体。执行此操作后，您不能再将指定类型的策略绑定到该根或该根中的任何组织单元或账号。这是在后台执行的异步请求。您可以使用ListRoots查看指定根的策略类型的状态。此操作只能由组织的管理账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`POST /v1/organizations/policies/disable`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --policy_type
    required    string    body    策略类型的名称，service_control_policy服务控制策略；tag_policy：标签策略。
  --root_id
    required    string    body    根的唯一标识符（ID）。
```

## 请求示例

```bash
hcloud Organizations DisablePolicyType --cli-profile=profileName --policy_type=value --root_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  root.id
    string    根的唯一标识符（ID）。
  root.urn
    string    根的统一资源名称。
  root.name
    string    根的名称。
  root.policy_types.[N].status
    string    与根关联的策略类型状态。要将指定类型的策略绑定到根或该根中的组织单元或账号，该策略必须在组织中可用，并在该根已启用。enabled：启用；pending_enable：启用中；disabled：禁用；pending_disable：禁用中。
  root.policy_types.[N].type
    string    策略类型的名称，service_control_policy：服务控制策略；tag_policy：标签策略。
  root.created_at
    string    根的创建时间。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "root": {
    "created_at": "2022-09-22T02:23:21Z",
    "id": "05261f923e80d3890f33c0056e9b3f80",
    "name": "paas_iam_573331",
    "policy_types": [
      {
        "status": "enabled",
        "type": "service_control_policy"
      }
    ],
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:policy:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/service_control_policy/p-b4wpejd02o66g0pvfinvsatp4t9krfum"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
