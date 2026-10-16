# ShowTaskDefectsStatistic

根据检查任务ID查询缺陷详情的统计

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/tasks/{{task_id}}/defects-statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    任务ID
```

## 请求示例

```bash
hcloud CodeArtsCheck ShowTaskDefectsStatistic --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  severity.critical
    integer    致命问题数
  severity.major
    integer    严重问题数
  severity.minor
    integer    一般问题数
  severity.suggestion
    integer    提示问题数
  status.unresolved
    integer    未解决
  status.resolved
    integer    已解决
  status.dismissed
    integer    已忽略
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "severity": {
    "critical": 120,
    "major": 877,
    "minor": 79,
    "suggestion": 3
  },
  "status": {
    "dismissed": 5,
    "resolved": 79,
    "unresolved": 877
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
