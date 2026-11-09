# AddSshKey

添加ssh公钥

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/user/keys`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --key
    optional    string    body    **参数解释：**
    key值。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  --title
    optional    string    body    **参数解释：**
    标题。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

## 请求示例

```bash
hcloud CodeArtsRepo AddSshKey/v4 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    integer    **参数解释：**
    密钥id。
  title
    string    **参数解释：**
    密钥名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  key
    string    **参数解释：**
    公钥。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": "2025-06-16T03:05:58+08:00",
  "id": 2112483822,
  "key": null,
  "title": 12312
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
