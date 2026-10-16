# ListDryRunPolicies

列出组织中的所有试运行策略。如果指定了资源ID，例如组织单元ID或账号ID，则将获得该资源已绑定的策略列表。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/organizations/dry-run-policies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    选择接口返回的信息的语言
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --attached_entity_id
    optional    string    query    根、组织单元或账号的唯一标识符（ID）。
  --limit
    optional    integer    query    页面中最大结果数量。
  --marker
    optional    string    query    分页标记。
```

## 请求示例

1. 执行 `hcloud Organizations ListDryRunPolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations ListDryRunPolicies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "attached_entity_id": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud Organizations ListDryRunPolicies --cli-profile=profileName --cli-jsonInput=request.json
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
  "policies": [
    {
      "description": "NFZ",
      "id": "p-M5lVaiMgFXD6Hmq6o4dvqbGk",
      "is_builtin": true,
      "name": "9`P41WII9Yn]",
      "type": "service_control_policy",
      "urn": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
