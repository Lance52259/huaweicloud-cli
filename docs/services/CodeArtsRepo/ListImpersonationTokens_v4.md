# ListImpersonationTokens

获取用户的个人访问令牌

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/users/impersonation-tokens`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --search
    optional    string    query    **参数解释：**
    检索内容
  --state
    optional    string    query    **参数解释：**
    状态 all 所有状态 active 活跃，未过期 inactive 非活跃，失效的。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListImpersonationTokens/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListImpersonationTokens/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "search": "value",
    "state": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListImpersonationTokens/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "active": false,
    "created_at": "2025-02-28T17:04:03+08:00",
    "description": null,
    "expires_at": "2025-03-30T00:00:00+08:00",
    "id": 27169,
    "impersonation": true,
    "name": "ss",
    "revoked": false,
    "scopes": [
      "download push"
    ]
  }
]
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
