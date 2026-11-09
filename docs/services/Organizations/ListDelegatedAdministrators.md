# ListDelegatedAdministrators

列出在此组织中指定为委派管理员的账号。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/organizations/delegated-administrators`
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
  --service_principal
    optional    string    query    服务主体的名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Organizations ListDelegatedAdministrators --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations ListDelegatedAdministrators --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "service_principal": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Organizations ListDelegatedAdministrators --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  delegated_administrators.[N].delegation_enabled_at
    string    将账号设置为委托管理员的日期。
  delegated_administrators.[N].account_id
    string    账号的唯一标识符（ID）。
  delegated_administrators.[N].account_urn
    string    账号的统一资源名称。
  delegated_administrators.[N].join_method
    string    账号加入组织的方式,invited：邀请加入，created：创建加入。
  delegated_administrators.[N].joined_at
    string    账号成为组织一部分的日期。
  delegated_administrators.[N].account_name
    string    账号名称
  page_info.next_marker
    string    如果存在，则表示可用的输出比当前响应中包含的输出多。在对操作的后续调用中，在标签请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null。
  page_info.current_count
    integer    本页返回条目数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "delegated_administrators": [
    {
      "account_id": "0a6d25d23900d45c0faac010e0fb4de0",
      "account_name": "paas_iam_573331",
      "account_urn": "urnstring",
      "delegation_enabled_at": "autoservice0922102321263V58H",
      "join_method": "invited",
      "joined_at": "2022-08-24T06:41:15Z"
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
