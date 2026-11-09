# ListAccountAgencies

列出账号分配给用户的所有委托或信任委托

- 云服务：IdentityCenterPortalAPI（IdentityCenterPortalAPI）
- 接口版本：v1
- 请求方式：`GET /v1/assigned-agencies`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --access-token
    required    string    header    创建令牌接口调用签发的访问令牌
  --account_id
    required    string    query    帐户的全局唯一标识符（ID）
  --limit
    optional    integer    query    页面中最大结果数量。
  --marker
    optional    string    query    分页标记。非分页的接口，不使用该值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenterPortalAPI ListAccountAgencies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterPortalAPI ListAccountAgencies --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "account_id": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenterPortalAPI ListAccountAgencies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agency_list.[N].account_id
    string    分配给用户的账号的全局唯一标识符（ID）
  agency_list.[N].agency_name
    string    分配给用户的委托或信任委托的名称
  agency_list.[N].permission_set_name
    string    权限集名称
  agency_list.[N].agency_urn
    string    委托或信任委托的统一资源名称（URN）
  agency_list.[N].description
    string    描述信息
  page_info
    string    包含分页信息的对象
  page_info.next_marker
    string    如果存在，则表示可用的输出比当前响应中包含的输出多。在对操作的后续调用中，在标签请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null
  page_info.current_count
    integer    本页返回条目数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_list": [
    {
      "account_id": "5146d03d8aaaaaaaaaaaabbae60620a5",
      "agency_name": "example-agency-name",
      "agency_urn": "example-agency-urn",
      "description": "example agency",
      "permission_set_name": "example-permission-set-name"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
