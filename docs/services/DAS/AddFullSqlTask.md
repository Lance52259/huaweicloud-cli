# AddFullSqlTask

创建全量SQL明细解析任务

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/full-sql/add-task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DAS AddFullSqlTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS AddFullSqlTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "datastore_type": "mysql",
    "db_list": [
      {}
    ],
    "end_at": 1742819500000,
    "keyword_list": [
      {}
    ],
    "node_id": "09ab88b8a12340569ac056af284011d9no01",
    "operation_list": [
      {}
    ],
    "start_at": 1742815900000,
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS AddFullSqlTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
