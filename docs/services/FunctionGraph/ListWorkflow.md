# ListWorkflow

查询函数流

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/workflows`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project
    optional    string    query    企业项目ID
  --limit
    optional    integer    query    分页查询，每页显示的条目数量，默认值为200
    limit大于200时，按照200处理
  --mode
    optional    string    query    函数流模式
    "NORMAL"标准函数流
    "EXPRESS"快速函数流
  --offset
    optional    integer    query    分页查询，分页的偏移量，默认值为0
    offset小于0时，按照0处理
  --workflow_name
    optional    string    query    函数流名称
```

## 请求示例

1. 执行 `hcloud FunctionGraph ListWorkflow --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph ListWorkflow --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project": "value",
    "limit": 1,
    "mode": "value",
    "offset": 1,
    "workflow_name": "value"
  }
}
```

```bash
hcloud FunctionGraph ListWorkflow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    返回所有满足条件的对象个数
  size
    integer    返回对象的大小
  workflows.[N].enable_stream_response
    boolean    函数流是否返回流式数据
  workflows.[N].id
    string    唯一标识ID，流程定义ID
  workflows.[N].workflow_urn
    string    函数工作流URN, 格式为：
    urn:fss:<region_id>:<project_id>:workflow:\<package\>:<workflow_name>:\<version\>
    注意：
    package当前只支持default
    version当前只支持latest
  workflows.[N].name
    string    流程定义名称
  workflows.[N].description
    string    流程定义描述
  workflows.[N].created_time
    string    流程创建时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  workflows.[N].updated_time
    string    流程修改时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  workflows.[N].created_by
    string    流程创建者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
