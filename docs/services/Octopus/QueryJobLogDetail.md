# QueryJobLogDetail

查询作业日志详情

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/data/logs/jobs/{{job_id}}/{{file_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file_name
    required    string    path    日志文件名
  --job_id
    required    integer    path    作业id
  --end_byte
    required    integer    query    查询结尾位置(字节)
  --start_byte
    required    integer    query    查询起始位置(字节)
```

## 请求示例

1. 执行 `hcloud Octopus QueryJobLogDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus QueryJobLogDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "file_name": "value",
    "job_id": 1,
    "project_id": "value"
  },
  "query": {
    "end_byte": 1,
    "start_byte": 1
  }
}
```

```bash
hcloud Octopus QueryJobLogDetail --cli-profile=profileName --cli-jsonInput=request.json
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
  payload.item
    string    日志详情
  payload.item.content
    string    内容
  payload.item.end_byte
    integer    文件末位字节
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_info": {
    "current_time": "string"
  },
  "payload": {
    "item": {
      "content": "string",
      "end_byte": 0
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
