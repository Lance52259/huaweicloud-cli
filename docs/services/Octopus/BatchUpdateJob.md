# BatchUpdateJob

批量更新作业

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`PUT /v1.0/{{project_id}}/data/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --[N].action
    required    string    body    操作类型
  --[N].id
    required    integer    body    作业id
```

## 请求示例

```bash
hcloud Octopus BatchUpdateJob --cli-profile=profileName --project_id=value --[N].action=value --[N].id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  meta_info
    string    -
  meta_info.current_time
    string    请求时间，UTC时间格式，时间为UTC标准时间
  payload
    string    实际返回信息
  payload.list
    array    返回结果列表
  payload.list.error_msg
    string    错误原因
  payload.list.id
    integer    作业id
  payload.list.result
    string    结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_info": {
    "current_time": "string"
  },
  "payload": {
    "list": [
      {
        "error_msg": "string",
        "id": 0,
        "result": "SUCCESS(成功)"
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
