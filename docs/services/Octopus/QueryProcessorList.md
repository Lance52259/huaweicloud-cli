# QueryProcessorList

查询算子列表

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/data/processors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    integer    query    算子id
  --limit
    optional    integer    query    返回个数上限
  --name
    optional    string    query    算子名称
  --offset
    optional    integer    query    查询偏移量
  --output_type.[N]
    optional    array<string>    query    输出类型
  --sort
    optional    string    query    排序方式
  --workspace_id
    optional    string    query    工作空间id
```

## 请求示例

1. 执行 `hcloud Octopus QueryProcessorList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus QueryProcessorList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "output_type.[N]": [
      "value1"
    ],
    "sort": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud Octopus QueryProcessorList --cli-profile=profileName --cli-jsonInput=request.json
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
    array    算子列表
  payload.list.config
    string    算子配置
  payload.list.config.command
    string    启动命令
  payload.list.create_at
    integer    创建时间，UTC标准时间毫秒时间戳
  payload.list.description
    string    描述
  payload.list.id
    integer    id
  payload.list.image_repo_id
    integer    镜像仓库id
  payload.list.image_version
    integer    镜像仓库版本号
  payload.list.name
    string    名称
  payload.list.output_type
    string    输出类型
  payload.list.project_id
    string    项目id
  payload.list.update_at
    integer    更新时间，UTC标准时间毫秒时间戳
  payload.list.user_id
    string    用户id
  payload.list.visibility
    string    可见范围
  payload.list.workspace_id
    string    工作空间id
  payload.page_info
    string    -
  payload.page_info.limit
    integer    返回个数上限
  payload.page_info.offset
    integer    查询偏移量
  payload.page_info.total
    integer    资源总数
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
        "config": {
          "command": "string"
        },
        "create_at": 0,
        "description": "string",
        "id": 0,
        "image_repo_id": 0,
        "image_version": 0,
        "name": "string",
        "output_type": "DATA_MARK(数据标记)",
        "project_id": "string",
        "update_at": 0,
        "user_id": "string",
        "visibility": "PRIVATE(私有)",
        "workspace_id": "string"
      }
    ],
    "page_info": {
      "limit": 0,
      "offset": 0,
      "total": 0
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
