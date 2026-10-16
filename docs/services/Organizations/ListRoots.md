# ListRoots

列出当前组织的根。此接口只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/organizations/roots`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --limit
    optional    integer    query    页面中最大结果数量。
  --marker
    optional    string    query    分页标记。
```

## 请求示例

```bash
hcloud Organizations ListRoots --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 100,
    "next_marker": "ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw"
  },
  "roots": {
    "created_at": "2022-08-24T06:31:46Z",
    "id": "r-rpjghpbmumu2hffplsj5edt1z3vybb94",
    "name": "root",
    "policy_types": [
      {
        "status": "enabled",
        "type": "service_control_policy"
      }
    ],
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:root:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/r-rpjghpbmumu2hffplsj5edt1z3vybb94"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
