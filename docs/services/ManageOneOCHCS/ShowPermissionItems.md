# ShowPermissionItems

查询许可控制项列表

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/permission/v1/sdk/items`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --filter
    optional    string    query    过滤条件
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowPermissionItems --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "LDC1MOL08": 1,
  "LDC1OCDL80": 100,
  "LDC1OCL66": 1,
  "LDC1SCL80": 100
}
```

## 常见错误码

该云服务暂无内置错误码数据。
