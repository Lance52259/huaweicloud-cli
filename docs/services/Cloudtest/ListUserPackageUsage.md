# ListUserPackageUsage

ListUserPackageUsage

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{project_id}}/package-usage`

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
hcloud Cloudtest ListUserPackageUsage --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    是否请求成功
  result.[N].name
    string    套餐类型
  result.[N].used_percent
    integer    套餐用量
  error.code
    string    错误码
  error.reason
    string    错误原因
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"success\",\n    \"result\": [\n        {\n            \"name\": \"test_duration\",\n            \"used_percent\": 0\n        }\n    ],\n    \"error\": null\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
