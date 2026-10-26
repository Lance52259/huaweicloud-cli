# ShowConfiguration

查询配置

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/configurations/{{config_key}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --config_key
    required    string    path    配置项键值
```

## 请求示例

```bash
hcloud OSM ShowConfiguration --cli-profile=profileName --config_key=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  config_key
    string    配置项键
  config_value
    string    配置项值
  error_code
    string    错误码
  error_msg
    string    错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config_key": "case.create-case.diagnose-list",
  "config_value": "test1,test2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
