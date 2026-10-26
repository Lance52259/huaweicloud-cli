# ListIcons

查询图标列表，包含图标名称、图标ID等信息。
1. 获取图标列表，获取的是当前vdc创建的图标以及default(默认图标)的集合


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/product/v3.0/icons`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    操作发生时的语言环境，中文是zh-cn，英文是en-us。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListIcons --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "icons": [
    {
      "create_vdc_id": "2324df54gg34",
      "file_name": "ddddd",
      "id": "ahe03d20d3323",
      "type": "user"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
