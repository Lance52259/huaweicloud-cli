# ShowSwitchoverInfo

查询灾备任务上一次倒换信息

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/switchover-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud DRS ShowSwitchoverInfo/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  last_switchover_time
    string    上次倒换完成时间点
  increment_check_point
    string    上次倒换任务位点信息
  target_safe_point
    string    上次倒换目标库倒换时位点
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "increment_check_point": "mysql-bin.000018:197;76707d28-ea54-11f0-871f-fa163ef21740:1-25",
  "last_switchover_time": "2025-12-01T10:30:45Z",
  "target_safe_point": "mysql-bin.000018:197;76707d28-ea54-11f0-871f-fa163ef21740:1-25"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
