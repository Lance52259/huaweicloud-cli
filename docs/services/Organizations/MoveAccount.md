# MoveAccount

将账号从其当前源位置（根或组织单元）移动到指定的目标位置（根或组织单元）。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`POST /v1/organizations/accounts/{{account_id}}/move`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --account_id
    required    string    path    账号的唯一标识符（ID）。
  --destination_parent_id
    required    string    body    要移入账号的根或组织单元的唯一标识符（ID）。
  --source_parent_id
    required    string    body    要移出账号的根或组织单元的唯一标识符（ID）。
```

## 请求示例

1. 执行 `hcloud Organizations MoveAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations MoveAccount --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "destination_parent_id": "value",
    "source_parent_id": "value"
  },
  "path": {
    "account_id": "value"
  }
}
```

```bash
hcloud Organizations MoveAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
