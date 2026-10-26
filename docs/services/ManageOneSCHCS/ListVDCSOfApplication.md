# ListVDCSOfApplication

查询当前用户有权限的应用下的VDC列表.

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v5.0/applications/user/vdcs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --page_no
    optional    string    query    分页查询的起始位置，1~1000
  --page_size
    optional    string    query    分页查询，每页查询数据条数的最大值，1~100
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListVDCSOfApplication --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "vdcs": [
    {
      "id": "9018fee7-bdb0-488f-8572-281bad5abfeb",
      "name": "xxxxxx"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
