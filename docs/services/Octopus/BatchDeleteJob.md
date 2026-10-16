# BatchDeleteJob

批量删除作业

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`DELETE /v1.0/{{project_id}}/data/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ids.[N]
    required    array<integer>    query    要删除的作业ID列表，最多50个
```

## 请求示例

1. 执行 `hcloud Octopus BatchDeleteJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus BatchDeleteJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ids.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud Octopus BatchDeleteJob --cli-profile=profileName --cli-jsonInput=request.json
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
