# ShowApiVersionInfo

查询指定版本号的API版本信息。

- 云服务：UGO（UGO）
- 接口版本：v1
- 请求方式：`GET /{{api_version}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --api_version
    required    string    path    需要查询的API版本号。
```

## 请求示例

```bash
hcloud UGO ShowApiVersionInfo --cli-profile=profileName --api_version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    版本ID。
  links
    string    版本详情的URL地址。
  version
    string    该版本API的微版本信息。
  status
    string    版本的状态。
  updated
    string    版本更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "v1",
  "links": "",
  "status": "CURRENT",
  "updated": "2021-05-24T05:44:04Z",
  "version": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
