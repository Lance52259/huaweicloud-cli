# ListTagResources

列出绑定到指定资源类型的标签。您可以将标签附加到组织中的账号、组织单元、根和策略。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/organizations/{{resource_type}}/{{resource_id}}/tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --resource_id
    required    string    path    根、组织单元、账号或策略的唯一标识符（ID）。
  --resource_type
    required    string    path    资源类型。枚举值：organizations:policies（服务策略）、organizations:ous（组织OU）、organizations:accounts（账号信息） 、organizations:roots：（根）。
  --limit
    optional    integer    query    页面中最大结果数量。
  --marker
    optional    string    query    分页标记。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Organizations ListTagResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations ListTagResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "resource_id": "value",
    "resource_type": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Organizations ListTagResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    标签键的密钥标识符或名称。
  tags.[N].value
    string    与标签键关联的字符串值。您可以将标签的值设置为空字符串，但不能将标签的值设置为NULL。
  page_info.next_marker
    string    如果存在，则表示可用的输出比当前响应中包含的输出多。在对操作的后续调用中，在标签请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null。
  page_info.current_count
    integer    本页返回条目数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 100,
    "next_marker": "ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw"
  },
  "tags": [
    {
      "key": "auto09230Uv5key",
      "value": "auto0923XXFmvalue"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
