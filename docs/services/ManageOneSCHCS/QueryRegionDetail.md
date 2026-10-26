# QueryRegionDetail

该接口用于查询区域详情。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3/regions/{{region_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --region_id
    required    string    path    指定区域ID
```

## 请求示例

```bash
hcloud ManageOneSCHCS QueryRegionDetail --cli-profile=profileName --region_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "region": {
    "description": "",
    "id": "test-pusb999999991",
    "links": {
      "self": "None/v3/regions/test-pusb999999991"
    },
    "locales": {
      "en-us": "region_name",
      "es-es": "tsdss",
      "pt-br": "we4sd",
      "zh-cn": "nl"
    },
    "parent_region_id": null,
    "type": "public"
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": {
    "code": 401,
    "message": "token is not found or expired.",
    "title": "Unauthorized"
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_msg": "404 Route Not Found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": {
    "code": 500,
    "message": "Internal Exception",
    "title": "Internal Server Error"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
