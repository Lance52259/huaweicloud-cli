# CreateAkSk

创建aksk。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/access-keys`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --descp
    optional    string    body    描述信息。
```

## 请求示例

```bash
hcloud APM CreateAkSk --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ak
    string    创建/删除的ak信息。
  sk
    string    创建/删除的sk信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ak": "vca******04j",
  "sk": "ktns******6iq6t9m"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
