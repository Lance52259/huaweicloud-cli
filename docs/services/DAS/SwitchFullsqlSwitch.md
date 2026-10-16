# SwitchFullsqlSwitch

开启/关闭全量SQL开关

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/fullsql/switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_type
    optional    string    query    引擎类型
  --instance_id
    optional    string    query    实例ID
```

## 请求示例

```bash
hcloud DAS SwitchFullsqlSwitch --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  open_status
    integer    开关状态
  retention_days
    integer    保留天数
  can_open
    boolean    是否能开启
  cant_open_msg
    string    不能开启的原因
  last_open_time
    number    上次开启时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "can_open": true,
  "cant_open_msg": "string",
  "last_open_time": 0,
  "open_status": 0,
  "retention_days": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
