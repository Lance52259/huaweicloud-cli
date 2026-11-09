# UpdateUserDnsMapping

更新用户DNS映射，执行器自定义映射

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dns-mapping`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --
    optional    string    body    -
```

## 请求示例

```bash
hcloud Cloudtest UpdateUserDnsMapping --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.reason
    string    错误原因
  reason
    string    错误原因
  result.dns.[N].domain_name
    string    域名信息
  result.dns.[N].ips.[N]
    array<string>    域名对应的IP
  status
    string    状态值，如success、error
  code
    string    错误码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"success\",\n    \"result\": {\n        \"dns\": [\n            {\n              \"ips\": [\n                \"127.0.0.1\"\n              ],\n              \"domain_name\": \"www.baidu.com\"\n            }\n        ]\n    },\n    \"reason\": null,\n    \"error\": null,\n    \"code\": null\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
