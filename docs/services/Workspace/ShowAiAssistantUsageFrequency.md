# ShowAiAssistantUsageFrequency

查询用户使用频次统计。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/users/ai-assistant/statistics/usage-frequency`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_time
    required    string    query    结束时间：由日期加时间组成，UTC格式，例如“2021-05-11T11:45:42Z”。
  --start_time
    required    string    query    开始时间：由日期加时间组成，UTC格式，例如“2021-05-11T11:45:42Z”。
  --count
    optional    integer    query    返回统计个数，默认为前10个用户的统计。
```

## 请求示例

```bash
hcloud Workspace ShowAiAssistantUsageFrequency --cli-profile=profileName --end_time=value --start_time=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].user_name
    string    桌面用户名。
  users.[N].use_count
    integer    用户使用次数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "users": [
    {
      "use_count": 10,
      "user_name": "623345XXX21545"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
