# ListCreateAccountStatuses

列出组织中指定状态的账号创建请求。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/organizations/create-account-status`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --limit
    optional    integer    query    页面中最大结果数量。
  --marker
    optional    string    query    分页标记。
  --states
    optional    array    query    要包含在响应中的一个或多个状态的列表。如果此参数不存在，则所有请求都包含在响应中。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Organizations ListCreateAccountStatuses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations ListCreateAccountStatuses --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "states": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Organizations ListCreateAccountStatuses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_account_statuses.[N].account_id
    string    如果账号创建成功，则为新账号的唯一标识符（ID）。
  create_account_statuses.[N].account_name
    string    账号名称
  create_account_statuses.[N].completed_at
    string    创建账号和完成请求的日期和时间。
  create_account_statuses.[N].created_at
    string    请求创建账号的日期和时间。
  create_account_statuses.[N].id
    string    请求的唯一标识符（ID）。您可以从创建账号的初始CreateAccount请求的响应中获得此值。
  create_account_statuses.[N].state
    string    创建账号的异步请求的状态，in_progress：处理中，succeeded：成功，failed：失败。
  create_account_statuses.[N].failure_reason
    string    如果请求失败，则说明失败原因。
  create_account_statuses.[N].failure_detail_msg.error_msg
    string    透传错误码
  create_account_statuses.[N].failure_detail_msg.encoded_authorization_message
    string    透传鉴权失败信息
  page_info.next_marker
    string    如果存在，则表示可用的输出比当前响应中包含的输出多。在对操作的后续调用中，在标签请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null。
  page_info.current_count
    integer    本页返回条目数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_account_statuses": [
    {
      "account_id": "0a6d25d23900d45c0faac010e0fb4de0",
      "account_name": "paas_iam_573331",
      "completed_at": "2022-08-24T06:41:15Z",
      "created_at": "2022-08-24T06:41:15Z",
      "failure_reason": "string",
      "id": "h-awjp43m7bz3b8jgy5v61jrfwakt3og8w",
      "state": "in_progress"
    }
  ],
  "page_info": {
    "current_count": 100,
    "next_marker": "ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
