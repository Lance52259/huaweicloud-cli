# ShowBlockStatistics

查询封堵统计数据

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/unblockservice/{{domain_id}}/block-statistics`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户id
```

## 请求示例

```bash
hcloud AAD ShowBlockStatistics/v1 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_unblocking_times
    integer    总解封次数
  manual_unblocking_times
    integer    人工解封次数
  automatic_unblocking_times
    integer    自动解封次数
  current_blocked_ip_numbers
    integer    当前封堵Ip数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "automatic_unblocking_times": 5,
  "current_blocked_ip_numbers": 1,
  "manual_unblocking_times": 3,
  "total_unblocking_times": 8
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
