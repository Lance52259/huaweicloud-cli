# ShowIfTaskNameRepeat

查询告警模板名称是否重复

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{service_id}}/alert-templates/name`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --name
    required    string    query    查询的模板名称
  --id
    optional    string    query    UUID
```

## 请求示例

```bash
hcloud Cloudtest ShowIfTaskNameRepeat --cli-profile=profileName --service_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pageNo
    integer    当前页
  pageSize
    integer    每页大小
  totalPage
    integer    总页数
  totalSize
    integer    总条数
  pageList.[N].createTime
    string    创建时间
  pageList.[N].createUser
    string    创建者
  pageList.[N].id
    string    UUID
  pageList.[N].remarks
    string    备注
  pageList.[N].testServiceId
    string    服务id
  pageList.[N].updateTime
    string    修改时间
  pageList.[N].updateUser
    string    修改者
  pageList.[N].name
    string    模板名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"ok\",\n    \"result\": {\n        \"pageNo\": 1,\n        \"pageSize\": 10,\n        \"totalPage\": 1,\n        \"totalSize\": 1,\n        \"pageList\": [\n            {\n                \"id\": \"c5cce9a476ec45ce96d5292b66a78b89\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"createUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"createTime\": 1659767211000,\n                \"updateUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"updateTime\": 1659767211000,\n                \"name\": \"555\",\n                \"remarks\": \"444\"\n            }\n        ]\n    }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
