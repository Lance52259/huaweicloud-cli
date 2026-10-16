# ShowEvent

获取测试事件详细信息

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/events/{{event_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --event_id
    required    string    path    测试事件ID
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
```

## 请求示例

```bash
hcloud FunctionGraph ShowEvent --cli-profile=profileName --project_id=value --event_id=value --function_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    测试事件ID。
  name
    string    测试事件名称。
  content
    string    测试事件content。
  last_modified
    number    上次修改的时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": "ewogICAgImJvZHkiOiAiIiwKICAgICJyZXF1ZXN0Q29udGV4d*****",
  "id": "3b659dc0-12fc-40dc-aa05-a321d9424cb3",
  "last_modified": 1597374286,
  "name": "event-k9r3"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
