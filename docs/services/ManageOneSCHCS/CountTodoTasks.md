# CountTodoTasks

查询符合条件的待办列表总数

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/todo/v1.0/count`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS CountTodoTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CountTodoTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS CountTodoTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
