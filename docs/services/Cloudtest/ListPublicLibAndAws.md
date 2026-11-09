# ListPublicLibAndAws

获取工程关联的公共aw信息和公共aw所属公共aw库信息

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/project/{{project_id}}/public_aw_lib_and_aws`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud Cloudtest ListPublicLibAndAws --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  error.code
    string    错误码
  error.reason
    string    错误原因
  reason
    string    失败原因
  result.[N].aw_tag
    string    公共关键字分组信息
  result.[N].document_link
    string    公共关键字帮助文档链接
  result.[N].is_favorite
    integer    保留字段
  result.[N].public_aw_description
    string    公共关键字描述
  result.[N].public_aw_id
    string    公共关键字唯一ID
  result.[N].public_aw_lib_id
    string    公共关键库唯一ID
  result.[N].public_aw_lib_name
    string    公共关键字库名称
  result.[N].public_aw_mark
    integer    保留字段
  result.[N].public_aw_name
    string    公共关键字名称
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"success\",\n    \"result\": [\n        {\n            \"public_aw_id\": \"dbc1256e4de44381bad5c426d9341b62\",\n            \"public_aw_name\": \"DubboClient\",\n            \"public_aw_description\": \"访问dubbo服务器。\",\n            \"public_aw_mark\": null,\n            \"is_favorite\": 1,\n            \"public_aw_lib_id\": \"2111fa8bc9724b999b2c1fea6bc1e8f2\",\n            \"public_aw_lib_name\": \"dubbo-operation-aw\",\n            \"aw_tag\": \"协议\",\n            \"document_link\": \"https://support.huaweicloud.com/usermanual-testman/cloudtest_01_1320.html\"\n        }\n    ],\n    \"reason\": null,\n    \"error\": null,\n    \"code\": null\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
