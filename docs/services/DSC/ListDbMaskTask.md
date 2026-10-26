# ListDbMaskTask

查询脱敏任务执行列表

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sdg/server/mask/dbs/templates/{{template_id}}/tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    string    path    模板ID
  --limit
    optional    integer    query    分页大小
  --offset
    optional    integer    query    页码
  --workspace_id
    optional    string    query    工作区ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DSC ListDbMaskTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC ListDbMaskTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "template_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DSC ListDbMaskTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].db_type
    string    DB类型
  tasks.[N].end_time
    integer    任务结束时间
  tasks.[N].execute_line
    integer    执行行数
  tasks.[N].id
    string    任务ID
  tasks.[N].progress
    integer    执行进度
  tasks.[N].run_status
    string    任务运行状态
  tasks.[N].start_time
    integer    任务开始时间
  tasks.[N].task_template_id
    string    任务模板ID
  tasks.[N].type
    string    任务类型
  total
    integer    脱敏任务总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "db_type": "MySQL",
      "end_time": 1658717568622,
      "execute_line": 100000,
      "id": "xxxxxxxxxxxx",
      "progress": 100,
      "run_status": "FINISHED",
      "start_time": 1658717544469,
      "task_template_id": "xxxxxxxxxxxx",
      "type": "MANUAL"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
