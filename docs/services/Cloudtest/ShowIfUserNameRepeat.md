# ShowIfUserNameRepeat

查询告警组用户名是否重复

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{service_id}}/alert/user/name`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --userId
    optional    string    query    用户ID
  --userName
    optional    string    query    用户名
```

## 请求示例

```bash
hcloud Cloudtest ShowIfUserNameRepeat --cli-profile=profileName --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"ok\",\n    \"result\": \"ok\"\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
