# ShowCustomSyncConfigcustomservice

服务编排同步的配置信息

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`GET /rdm_{{appName}}_app/services/rdm/basic/api/customservice/syncConfiguration`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --appName
    required    string    path    appName
```

## 请求示例

```bash
hcloud IDT ShowCustomSyncConfigcustomservice --cli-profile=profileName --appName=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    中文名称
  nameEn
    string    英文名称
  url
    string    用于存要跳转的url数据
  value
    string    配置值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "string",
  "nameEn": "string",
  "url": "string",
  "value": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
