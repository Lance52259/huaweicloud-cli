# CreateOrganizationalUnit

在根或父组织单元中创建组织单元。组织单元是账号的容器，使您能够对账号进行分组管理，并根据业务要求应用策略。此操作只能由组织的管理账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`POST /v1/organizations/organizational-units`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --name
    required    string    body    要分配给新组织单元的名称。
  --parent_id
    required    string    body    要在其中创建新组织单元的根或组织单元的唯一标识符。
  --tags.[N].key
    optional    string    body    标签键的密钥标识符或名称。
  --tags.[N].value
    optional    string    body    与标签键关联的字符串值。您可以将标签的值设置为空字符串，但不能将标签的值设置为NULL。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Organizations CreateOrganizationalUnit --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations CreateOrganizationalUnit --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "name": "string",
    "parent_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Organizations CreateOrganizationalUnit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  organizational_unit.id
    string    与组织单元关联的唯一标识符（ID）。
  organizational_unit.urn
    string    组织单元的统一资源名称。
  organizational_unit.name
    string    组织单元的名称。
  organizational_unit.created_at
    string    组织单元的创建时间。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "organizational_unit": {
    "created_at": "2022-09-23T07:27:28Z",
    "id": "ou-fi0rv9jbjgc6nifokh65jjo8c24fnujv",
    "name": "autoOU0923152728692gqQc",
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:ou:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/ou-fi0rv9jbjgc6nifokh65jjo8c24fnujv"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
