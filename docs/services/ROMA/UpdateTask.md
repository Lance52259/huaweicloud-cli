# UpdateTask

更新普通任务

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/fdi/instances/{{instance_id}}/tasks/{{task_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --task_id
    required    string    path    任务ID
  --task.source_datasource_id
    required    string    body    源端数据源ID
  --task.target_datasource_id
    required    string    body    目标端数据源ID
  --task.task_name
    required    string    body    任务名称，只能以字母、数字为开头，包含字母、数字和 . _ -  3~100个字符
  --task.task_type
    required    string    body    任务类型
    - REALTIME (实时)
    - TIMING (定时)
  --task_detail
    required    string    body    参数类型为string，参数结构参照附录中“数据集成参数说明>RawFormDataRequest”章节
  --task.description
    optional    string    body    描述信息
  --task.task_tag
    optional    string    body    任务标签,只能包含字母、数字、中划线、下划线
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA UpdateTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "task": {
      "description": "crate task",
      "source_datasource_id": "30969b205e8f4392a25fb321112d1753",
      "target_datasource_id": "30969b205e8f4392a25fb321112d1753",
      "task_name": "fdi_task_v2mysql-tomysql",
      "task_tag": "fdi_autotest",
      "task_type": "TIMING"
    },
    "task_detail": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA UpdateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task.task_id
    string    任务ID, 可为空
  task.task_name
    string    任务名称，只能以字母、数字为开头，包含字母、数字和 . _ -  3~100个字符
  task.task_type
    string    任务类型
    - realtime (实时)
    - timing (定时)
  task.status
    string    任务状态,
    - stop (0停止\未启动)
    - running (1运行中)
  task.project_id
    string    项目ID
  task.source_datasource_id
    string    源端数据源ID
  task.target_datasource_id
    string    目标端数据源ID
  task.source_datasource_name
    string    源端数据源的名称
  task.target_datasource_name
    string    目标端数据源的名称
  task.source_app_id
    string    源端数据源所属集成应用ID
  task.target_app_id
    string    目标端数据源所属集成应用ID
  task.source_app_name
    string    源端数据源所属集成应用名称
  task.target_app_name
    string    目标端数据源所属集成应用名称
  task.created_date
    integer    创建时间
  task.last_modified_date
    integer    最近一次的修改时间
  task.description
    string    描述信息
  task.task_tag
    string    任务标签,只能包含字母、数字、中划线、下划线
  task_detail
    string    参数类型为string，参数结构参照附录中“数据集成参数说明>RawFormDataResponse”章节
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
