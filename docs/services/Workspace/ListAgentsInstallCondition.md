# ListAgentsInstallCondition

展示桌面安装监控插件详情。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktops/agents`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_id
    optional    string    query    桌面ID。
  --desktop_name
    optional    string    query    桌面名称。
  --desktop_pool_id
    optional    string    query    桌面池id。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --ip_address
    optional    string    query    ip地址。
  --is_installed
    optional    boolean    query    插件是否已安装。
  --limit
    optional    integer    query    每页显示的数量。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --status
    optional    string    query    桌面状态。
```

## 请求示例

1. 执行 `hcloud Workspace ListAgentsInstallCondition --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListAgentsInstallCondition --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_id": "value",
    "desktop_name": "value",
    "desktop_pool_id": "value",
    "enterprise_project_id": "value",
    "ip_address": "value",
    "is_installed": true,
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud Workspace ListAgentsInstallCondition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agents_condition.[N].desktop_id
    string    桌面的desktopId。
  agents_condition.[N].desktop_name
    string    桌面名称。
  agents_condition.[N].desktop_pool_id
    string    桌面池id。
  agents_condition.[N].status
    string    桌面运行状态。
  agents_condition.[N].task_status
    string    桌面的任务状态。
  agents_condition.[N].ip_address
    string    ip地址。
  agents_condition.[N].enterprise_project_id
    string    企业项目ID。
  agents_condition.[N].process
    integer    桌面任务进度， 取值范围0-100以及null，null表示该桌面无任务，0-100表明该任务进度的百分比。
  agents_condition.[N].agent_info.[N].agent_name
    string    插件名称。
  agents_condition.[N].agent_info.[N].agent_version
    string    插件版本。
  agents_condition.[N].agent_info.[N].is_installed
    boolean    是否安装插件（是否）。
  total_count
    integer    总共条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agents_condition": [
    {
      "agent_info": [
        {
          "agent_name": "string",
          "agent_version": "string",
          "is_installed": true
        }
      ],
      "desktop_id": "string",
      "desktop_name": "string",
      "desktop_pool_id": "string",
      "enterprise_project_id": "string",
      "ip_address": "string",
      "process": 0,
      "status": "string",
      "task_status": "string"
    }
  ],
  "total_count": 2147483647
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
