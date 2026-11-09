# ShowBestPracticeDetails

查询最近一次成功的治理成熟度检测的详情。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/best-practice/detection-details`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud RGC ShowBestPracticeDetails --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].check_item
    integer    检查项编号
  [N].check_item_name
    string    检查项描述
  [N].risk_description
    string    检查项风险描述
  [N].result
    string    检测结果
  [N].scene
    string    八大领域的细分场景
  [N].risk_level
    string    风险等级
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_item": 1102,
  "check_item_name": "string",
  "result": "Compliant",
  "risk_description": "string",
  "risk_level": "high",
  "scene": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
