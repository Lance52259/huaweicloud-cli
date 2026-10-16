# ListCloseAccountStatuses

列出组织中指定状态的账号关闭请求。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/organizations/close-account-status`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --states.[N]
    optional    array<string>    query    要包含在响应中的一个或多个状态的列表。如果此参数不存在，则所有请求都包含在响应中。
```

## 请求示例

1. 执行 `hcloud Organizations ListCloseAccountStatuses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations ListCloseAccountStatuses --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "states.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud Organizations ListCloseAccountStatuses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "close_account_statuses": [
    {
      "account_id": "0a6d25d23900d45c0faac010e0fb4de0",
      "created_at": "2022-08-24T06:41:15Z",
      "failure_reason": "string",
      "organization_id": "o-awjp43m7bz3b8jgy5v61jrfwakt3og8w",
      "state": "pending_closure",
      "updated_at": "2022-08-24T06:41:15Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
