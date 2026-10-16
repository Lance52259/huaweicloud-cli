# ListRdsInstanceConfigurationsNew

查询RDS实例参数

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/get-rds-instance-configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    query    实例ID
```

## 请求示例

```bash
hcloud DAS ListRdsInstanceConfigurationsNew --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].restart_required
    boolean    是否需要重启
  [N].readonly
    boolean    是否只读
  [N].name
    string    参数名
  [N].value
    string    参数值
  [N].value_range
    string    参数区间
  [N].type
    string    参数类型
  [N].description
    string    参数描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "description": "string",
    "name": "string",
    "readonly": true,
    "restart_required": true,
    "type": "string",
    "value": "string",
    "value_range": "string"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
