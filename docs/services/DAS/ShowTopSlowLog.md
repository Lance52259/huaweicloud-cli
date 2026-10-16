# ShowTopSlowLog

获取Top慢日志

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/tenant-panel/get-top-slow-log`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_at
    required    integer    query    结束时间（Unix timestamp，毫秒）
  --num
    required    integer    query    TOP数量
  --start_at
    required    integer    query    开始时间（Unix timestamp，毫秒）
```

## 请求示例

```bash
hcloud DAS ShowTopSlowLog --cli-profile=profileName --project_id=value --end_at=1 --num=1 --start_at=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  top_slow_log_list.[N].instance_id
    string    实例ID
  top_slow_log_list.[N].instance_name
    string    实例名称
  top_slow_log_list.[N].slow_log_num
    integer    慢SQL数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
