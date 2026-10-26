# ShowWorkflowVersionDetail

根据用户id查询编排id与版本号

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/moautoops/v1/workflows/{{userIdentity}}/versions`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --userIdentity
    required    string    path    编排用户Id。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowWorkflowVersionDetail --cli-profile=profileName --userIdentity=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "details": [
    {
      "id": "0F46116056654CFEB2496AFEC21D1B28",
      "version": 1
    },
    {
      "id": "C5B72D1287354E738EF1F20731CE2A98",
      "version": 2
    },
    {
      "id": "2F2528B6B6404859973BB9E67B724B2A",
      "version": 3
    },
    {
      "id": "25A98D62C29540B4812BF24ED9D3C66B",
      "version": 4
    }
  ],
  "total": 4
}
```

## 常见错误码

该云服务暂无内置错误码数据。
