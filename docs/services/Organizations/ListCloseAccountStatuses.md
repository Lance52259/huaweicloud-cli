# ListCloseAccountStatuses

列出组织中指定状态的账号关闭请求。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/organizations/close-account-status`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --states
    optional    array    query    要包含在响应中的一个或多个状态的列表。如果此参数不存在，则所有请求都包含在响应中。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Organizations ListCloseAccountStatuses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations ListCloseAccountStatuses --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "states": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Organizations ListCloseAccountStatuses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  close_account_statuses.[N].account_id
    string    账号的唯一标识符（ID）。
  close_account_statuses.[N].created_at
    string    请求关闭账号的日期和时间。
  close_account_statuses.[N].updated_at
    string    请求关闭账号状态更新的日期和时间。
  close_account_statuses.[N].organization_id
    string    组织的唯一标识符（ID）。
  close_account_statuses.[N].state
    string    关闭账号的状态，pending_closure：关闭中，suspended：已关闭
  close_account_statuses.[N].failure_reason
    string    如果请求失败，则说明失败原因。
```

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
