# ListImpersonationTokens

获取用户的个人访问令牌

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/users/impersonation-tokens`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListImpersonationTokens/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListImpersonationTokens/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListImpersonationTokens/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    **参数解释：**
    唯一标识id。
  [N].name
    string    **参数解释：**
    名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].revoked
    boolean    **参数解释：**
    是否撤销。
  [N].created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].scopes.[N]
    array<string>    **参数解释：**
    scope权限。
    **取值范围：**
    字符串长度不少于0，不超过1000。
  [N].active
    boolean    **参数解释：**
    是否可用。
  [N].expires_at
    string    **参数解释：**
    过期时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].impersonation
    boolean    **参数解释：**
    是否为个人token。
  [N].description
    string    **参数解释：**
    描述。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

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
