# ShowAlarmConfig

查询告警设置

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/alarm`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud AAD ShowAlarmConfig/v2 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  blackhole
    string    0开启 1关闭
  ddos
    string    0开启 1关闭
  topic_name
    string    topic名称
  topic_urn
    string    topic订阅链接
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "blackhole": 0,
  "ddos": 0,
  "topic_name": "topic_name",
  "topic_urn": "topic_urn"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_description": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
