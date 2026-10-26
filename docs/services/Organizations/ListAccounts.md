# ListAccounts

列出组织中的账号。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。如果指定父级组织单元，则将获得作为父级直系子级的所有账号的列表。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/organizations/accounts`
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
  --parent_id
    optional    string    query    父节点（根或组织单元）的唯一标识符（ID）。
  --with_register_contact_info
    optional    boolean    query    是否返回账号邮箱、手机号信息。若此参数为True，Limit最多200。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Organizations ListAccounts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations ListAccounts --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "parent_id": "value",
    "with_register_contact_info": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Organizations ListAccounts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accounts": [
    {
      "email": null,
      "id": "05261f923e80d3890f33c0056e9b3f80",
      "intl_number_prefix": "null,",
      "join_method": "invited",
      "joined_at": "2022-08-24T06:41:15Z",
      "mobile_phone": "null,",
      "name": "paas_iam_573331",
      "status": "active",
      "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:account:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/05261f923e80d3890f33c0056e9b3f80"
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
