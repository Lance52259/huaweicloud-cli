# DisablePolicyType

禁用根中的策略类型。只有在根中启用了特定类型的策略，才能将该类型的策略绑定到根中的实体。执行此操作后，您不能再将指定类型的策略绑定到该根或该根中的任何组织单元或账号。这是在后台执行的异步请求。您可以使用ListRoots查看指定根的策略类型的状态。此操作只能由组织的管理账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`POST /v1/organizations/policies/disable`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
