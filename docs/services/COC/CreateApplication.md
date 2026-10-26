# CreateApplication

创建应用。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/applications`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    body    应用名称。
  --description
    optional    string    body    描述信息。
  --parent_id
    optional    string    body    父节点id。
```

## 请求示例

```bash
hcloud COC CreateApplication --cli-profile=profileName --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    CloudCMDB分配的uuid。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
