# DeleteSqlLimitingRecord

删除SQL限流记录

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limiting/del-sql-limiting-record`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --engine_type
    required    string    body    数据库引擎类型
  --item_ids
    required    string    body    SQL限流规则ID，可组合，用逗号分隔
```

## 请求示例

```bash
hcloud DAS DeleteSqlLimitingRecord --cli-profile=profileName --project_id=value --instance_id=value --engine_type=value --item_ids=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    boolean    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
