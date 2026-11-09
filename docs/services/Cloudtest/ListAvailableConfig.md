# ListAvailableConfig

获取当前局点功能是否开启

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/available/config`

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
hcloud Cloudtest ListAvailableConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  error.code
    string    错误码
  error.detail.custom_aw_available
    boolean    自定义关键字是否开通
  error.detail.public_aw_available
    boolean    系统关键字是否开通
  error.detail.refresh_aw_available
    boolean    一键刷新功能是否开通
  error.reason
    string    错误原因
  reason
    string    失败原因
  result.custom_aw_available
    boolean    自定义关键字是否开通
  result.public_aw_available
    boolean    系统关键字是否开通
  result.refresh_aw_available
    boolean    一键刷新功能是否开通
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"success\",\n    \"result\": {\n        \"public_aw_available\": true,\n        \"custom_aw_available\": true,\n        \"refresh_aw_available\": true\n    },\n    \"reason\": null,\n    \"error\": null,\n    \"code\": null\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
