# ShowCrlData

获取crl信息接口

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/unify-cert/v3/crl/query`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --caName
    optional    string    query    CA名称
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowCrlData --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "crl": ""
  },
  "errorMsg": "success",
  "resultCode": "00000000"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
