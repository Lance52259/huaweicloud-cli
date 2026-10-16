# CreateAccount

创建一个账号，生成的账号将自动成为调用此接口的账号所属组织的成员。此操作只能由组织的管理账号调用。组织云服务将在新账号中创建所需的服务关联委托和账号访问委托。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`POST /v1/organizations/accounts`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --name
    required    string    body    账号名称
  --agency_name
    optional    string    body    委托名称
  --description
    optional    string    body    描述信息。
  --email
    optional    string    body    邮箱
  --phone
    optional    string    body    手机号码
  --tags.[N].key
    optional    string    body    标签键的密钥标识符或名称。
  --tags.[N].value
    optional    string    body    与标签键关联的字符串值。您可以将标签的值设置为空字符串，但不能将标签的值设置为NULL。
```

## 请求示例

1. 执行 `hcloud Organizations CreateAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations CreateAccount --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "description": "value",
    "email": "value",
    "name": "value",
    "phone": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud Organizations CreateAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "create_account_status": {
    "account_id": "0a6d25d23900d45c0faac010e0fb4de0",
    "account_name": "paas_iam_573331",
    "completed_at": "2022-08-24T06:41:15Z",
    "created_at": "2022-08-24T06:41:15Z",
    "failure_reason": "string",
    "id": "h-awjp43m7bz3b8jgy5v61jrfwakt3og8w",
    "state": "in_progress"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
