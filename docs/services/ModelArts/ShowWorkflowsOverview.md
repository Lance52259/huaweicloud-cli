# ShowWorkflowsOverview

获取Workflow工作流统计信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/workflows/overview`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    optional    string    query    工作流描述信息。
  --name
    optional    string    query    工作流名称。填写1-64位，仅包含英文、数字、下划线（_）和中划线（-），并且以英文开头的名称。
  --search_type
    optional    string    query    过滤方式。可选值如下：
    - equal表示精确匹配。
    - contain表示模糊匹配。
    
    具体过滤的字段，由各个接口额外定义参数。例如Workflow支持按照名称（name）进行过滤，则相应的过滤字段为name。name=workflow&search_type=contain表示查询名称中含有Workflow字样的所有工作流。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. 执行 `hcloud ModelArts ShowWorkflowsOverview --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ShowWorkflowsOverview --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": "value",
    "name": "value",
    "search_type": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ShowWorkflowsOverview --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  stat.{*}
    integer    状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "stat": {
    "abnormal": 0,
    "completed": 1,
    "init": 0,
    "never_executed": 0,
    "running": 0,
    "stopped": 0
  },
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
