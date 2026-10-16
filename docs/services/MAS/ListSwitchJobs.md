# ListSwitchJobs

查询应用级切换任务列表

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/applications/{{application_id}}/switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    -
  --instance_id
    required    string    path    -
  --page
    optional    integer    query    -
  --size
    optional    integer    query    -
```

## 请求示例

1. 执行 `hcloud MAS ListSwitchJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MAS ListSwitchJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "page": 1,
    "size": 1
  }
}
```

```bash
hcloud MAS ListSwitchJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    -
  data.[N].action
    string    -
  data.[N].application_id
    string    -
  data.[N].created_date
    string    -
  data.[N].id
    string    -
  data.[N].status
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "data": [
    {
      "action": "string",
      "application_id": "string",
      "created_date": "string",
      "id": "string",
      "status": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
