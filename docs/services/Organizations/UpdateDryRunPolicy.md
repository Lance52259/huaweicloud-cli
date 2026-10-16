# UpdateDryRunPolicy

更新试运行策略，可以更新试运行策略的名称、描述或内容。如果不提供任何参数，则策略将保持不变。您不能更改策略的类型。此操作只能由组织的管理账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`PATCH /v1/organizations/dry-run-policies/{{policy_id}}`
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
  --policy_id
    required    string    path    策略的唯一标识符（ID）。
  --content
    optional    string    body    要添加到新策略的策略文本内容。
  --description
    optional    string    body    要分配给策略的可选说明。
  --name
    optional    string    body    要分配给策略的名称。
```

## 请求示例

1. 执行 `hcloud Organizations UpdateDryRunPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations UpdateDryRunPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "content": "value",
    "description": "value",
    "name": "value"
  },
  "path": {
    "policy_id": "value"
  }
}
```

```bash
hcloud Organizations UpdateDryRunPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy": {
    "content": "{\"Version\":\"5.0\",\"Statement\":[{\"Sid\":\"Statement1\",\"Effect\":\"Allow\",\"Action\":[\"*\"],\"Resource\":[\"*\"]}]}",
    "policy_summary": {
      "description": "newdesc",
      "id": "p-xce633owqm0o1c929wno7l850z2rdr4m",
      "is_builtin": false,
      "name": "auto09231619598990t1HPolicyName",
      "type": "service_control_policy",
      "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:policy:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/service_control_policy/p-b4wpejd02o66g0pvfinvsatp4t9krfum"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
