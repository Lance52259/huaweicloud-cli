# ListPlugins

查询插件列表。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/rabbitmq/plugins`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud RabbitMQ ListPlugins --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  plugins_modifying
    boolean    插件是否在变更中。
  plugins.[N].running
    boolean    是否运行。
  plugins.[N].enable
    boolean    是否启用。
  plugins.[N].name
    string    插件名称。
  plugins.[N].version
    string    插件版本。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "plugins": [
    {
      "enable": true,
      "name": "string",
      "running": true,
      "version": "string"
    }
  ],
  "plugins_modifying": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
