# CountTodoTasks

查询符合条件的待办列表总数

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/todo/v1.0/count`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --limit
    optional    string    query    分页查询，每页查询数据条数的最大值，1~50 ，默认值：10。
  --name
    optional    string    query    任务名称
  --service_type
    optional    string    query    任务类型，包含申请资源、事件工单等。
  --source_system
    optional    string    query    来源系统
  --start
    optional    string    query    分页查询，起始值，0~999999999，默认值：0。
  --status
    optional    string    query    任务状态
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CountTodoTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CountTodoTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": "value",
    "name": "value",
    "service_type": "value",
    "source_system": "value",
    "start": "value",
    "status": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CountTodoTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "todos": [],
  "total": 10
}
```

## 常见错误码

该云服务暂无内置错误码数据。
