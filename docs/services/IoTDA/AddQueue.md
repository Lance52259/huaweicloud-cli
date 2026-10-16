# AddQueue

应用服务器可调用此接口在物联网平台创建一个AMQP队列。每个租户只能创建100个队列，若超过规格，则创建失败，若队列名称与已有的队列名称相同，则创建失败。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/amqp-queues`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --queue_name
    required    string    body    **参数说明**：队列名称，同一租户不允许重复。
    **取值范围**：长度不低于8不超过128，只允许字母、数字、下划线（_）、连接符（-）、间隔号（.）、冒号（:）的组合。
```

## 请求示例

```bash
hcloud IoTDA AddQueue --cli-profile=profileName --project_id=value --queue_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  queue_id
    string    队列ID，用于唯一标识一个队列。
  queue_name
    string    队列名称，同一租户不允许重复。
  create_time
    string    在物联网平台创建队列的时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  last_modify_time
    string    在物联网平台最后修改队列的时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "create_time": "20190303T081011Z",
  "last_modify_time": "20190303T081011Z",
  "queue_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "queue_name": "myQueue0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
