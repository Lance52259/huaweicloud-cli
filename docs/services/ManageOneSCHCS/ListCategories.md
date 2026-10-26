# ListCategories

批量查询已经注册的产品目录信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/categories"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/categories`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListCategories --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "categories": [
    {
      "css": "Network",
      "id": 3,
      "locale": "en-us",
      "name": "Network",
      "order": 1,
      "seqId": 4671751145141
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
