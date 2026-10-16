# ModifyInstanceConfigs

修改实例配置。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --kafka_configs.[N].name
    optional    string    body    修改的配置名称。
  --kafka_configs.[N].value
    optional    string    body    配置的修改值。
```

## 请求示例

```bash
hcloud Kafka ModifyInstanceConfigs --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    配置修改任务ID。
  dynamic_config
    integer    本次修改动态配置参数个数。
  static_config
    integer    本次修改静态配置参数个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dynamic_config": 0,
  "job_id": "8abfa7b38ba79a20018ba9afc550576a",
  "static_config": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
