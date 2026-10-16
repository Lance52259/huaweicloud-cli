# UpdateInstanceAutoCreateTopic

开启或关闭实例自动创建Topic功能。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/autotopic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --enable_auto_topic
    required    boolean    body    是否开启自动创建Topic功能。
```

## 请求示例

```bash
hcloud Kafka UpdateInstanceAutoCreateTopic --cli-profile=profileName --project_id=value --instance_id=value --enable_auto_topic=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enable_auto_topic
    boolean    **参数解释**：
    是否开启自动创建Topic功能。
    **取值范围**：
    - true：开启自动创建Topic功能。
    - false：关闭自动创建Topic功能。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enable_auto_topic": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
