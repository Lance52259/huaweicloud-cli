# ListEnvTags

查询环境标签接口。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/cmdb/tag/get-env-tag-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-business-id
    required    integer    header    应用id。
  --business_id
    required    integer    body    应用id。
  --keyword
    optional    string    body    关键字。
  --page_enable
    optional    boolean    body    是否分页。
  --page_number
    optional    integer    body    每页容量。
  --page_size
    optional    integer    body    当前页码。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APM ListEnvTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ListEnvTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "business_id": 0,
    "keyword": "string",
    "page_enable": true,
    "page_number": 0,
    "page_size": 0
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APM ListEnvTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  env_tags.[N].name
    string    环境标签名称。
  env_tags.[N].business_id
    integer    应用id。
  env_tags.[N].uuid
    string    UUID。
  env_tags.[N].descp
    string    描述信息。
  env_tags.[N].creator_id
    integer    创建者id。
  env_tags.[N].env_id_list.[N]
    array<integer>    环境id列表。
  env_tags.[N].id
    integer    环境标签id。
  env_tags.[N].gmt_create
    string    创建时间。
  env_tags.[N].gmt_modify
    string    修改时间。
  total_count
    integer    总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "env_tags": [
    {
      "businessId": 162,
      "creatorId": null,
      "descp": null,
      "envIdList": null,
      "gmt_create": "2022-10-25T02:18:44.000+00:00",
      "gmt_modify": "2022-10-25T02:18:44.000+00:00",
      "id": 72,
      "name": "suzhou-roma-2",
      "uuid": "e9c8f632*********cbfcfa148c0"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
