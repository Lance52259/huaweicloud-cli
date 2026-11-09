# ListCasesStatus

批量获取用例状态

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v2/querycasestatus`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --testServiceId
    required    string    query    projectUUId
  --
    optional    string    body    -
```

## 请求示例

```bash
hcloud Cloudtest ListCasesStatus --cli-profile=profileName --testServiceId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.reason
    string    错误原因
  result.casesStatusJA.[N]
    array<object>    -
  status
    string    状态值，如success、error
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"success\",\n    \"result\": {\n        \"casesStatusJA\": [\n            {\n                \"caseId\": \"v91j0000vl6b2b2e\",\n                \"latestTime\": \"2024-06-21 14:09:54\",\n                \"successTimes\": 0,\n                \"executeTimes\": 1,\n                \"totalExecuteTimes\": 1,\n                \"executeDuration\": \"00:00:01.108\",\n                \"result\": \"0\",\n                \"status\": \"success\"\n            }\n        ]\n    },\n    \"error\": null\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
