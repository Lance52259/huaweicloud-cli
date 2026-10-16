# AddFullSqlTask

创建全量SQL明细解析任务

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/full-sql/add-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID
  --datastore_type
    required    string    body    数据库引擎
  --end_at
    required    integer    body    结束时间（Unix timestamp），单位：毫秒
  --start_at
    required    integer    body    开始时间（Unix timestamp），单位：毫秒
  --db_list.[N]
    optional    array<string>    body    数据库列表，最大长度20
  --keyword_list.[N]
    optional    array<string>    body    关键字列表，最大长度20
  --node_id
    optional    string    body    节点ID，有值时创建节点维度任务
  --operation_list.[N]
    optional    array<string>    body    操作类型列表，最大长度20
  --status_list.[N]
    optional    array<string>    body    执行状态列表，"0"为成功，"1"为失败，最大长度20
  --thread_id_list.[N]
    optional    array<string>    body    线程id列表，最大长度20
  --user_list.[N]
    optional    array<string>    body    用户名列表，最大长度20
```

## 请求示例

1. 执行 `hcloud DAS AddFullSqlTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS AddFullSqlTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "datastore_type": "value",
    "db_list": [
      {}
    ],
    "end_at": 1,
    "keyword_list": [
      {}
    ],
    "node_id": "value",
    "operation_list": [
      {}
    ],
    "start_at": 1,
    "status_list": [
      {}
    ],
    "thread_id_list": [
      {}
    ],
    "user_list": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS AddFullSqlTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    integer    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
