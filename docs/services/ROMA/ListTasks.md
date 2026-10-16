# ListTasks

查询任务列表

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fdi/instances/{{instance_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --execute_status
    optional    string    query    执行状态，可为空
    - UNSTARTED (未启动)
    - WAITING (等待执行)
    - RUNNING (执行中)
    - SUCCESS (执行成功)
    - CANCELLED (任务取消)
    - ERROR (执行异常)
  --limit
    optional    integer    query    每页显示条目数量，最大数量999，超过999后只返回999
  --name
    optional    string    query    模糊匹配任务名称，可为空
  --offset
    optional    integer    query    分页查询，分页的偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --sort_field
    optional    string    query    查询排序的条件
  --sort_type
    optional    string    query    排序类型，可为空
    - ASC (升序)
    - DESC (降序)
  --source_app_id
    optional    string    query    源端数据源所属集成应用ID，可为空
  --source_datasource_id
    optional    string    query    源端数据源ID，可为空
  --status
    optional    integer    query    任务状态，可为空
    - 0 （停止/未启动）
    - 1 （运行中）
  --target_app_id
    optional    string    query    目标端数据源所属集成应用ID，可为空
  --target_datasource_id
    optional    string    query    目标端数据源ID，可为空
  --task_id
    optional    string    query    任务ID，可为空
  --task_tag
    optional    string    query    任务标签，可为空
  --task_type
    optional    string    query    任务类型
    - realtime (实时)
    - timing (定时)
```

## 请求示例

1. 执行 `hcloud ROMA ListTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "execute_status": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "source_app_id": "value",
    "source_datasource_id": "value",
    "status": 1,
    "target_app_id": "value",
    "target_datasource_id": "value",
    "task_id": "value",
    "task_tag": "value",
    "task_type": "value"
  }
}
```

```bash
hcloud ROMA ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    查询任务列表任务总个数
  size
    integer    查询任务列表返回的当前页的任务个数
  entities.[N].task_id
    string    任务ID
  entities.[N].task_name
    string    任务名称
  entities.[N].task_type
    string    任务类型
    - REALTIME (实时)
    - TIMING (定时)
  entities.[N].status
    integer    任务状态
    - 0 (停止/未启动)
    - 1 (运行中)
  entities.[N].created_date
    string    创建时间
  entities.[N].version
    string    任务的版本
  entities.[N].last_modified_time
    integer    上次修改时间
  entities.[N].execute_status
    string    任务执行状态
     - UNSTARTED (未启动)
     - WAITING (等待执行)
     - RUNNING (执行中)
     - SUCCESS (执行成功)
     - CANCELLED (任务取消)
     - ERROR (执行异常)
  entities.[N].source_app_id
    string    源端数据源所属应用ID
  entities.[N].target_app_id
    string    目标端数据源所属应用ID
  entities.[N].source_instance_id
    string    源端实例ID
  entities.[N].target_instance_id
    string    目标端实例ID
  entities.[N].ext_type
    string    组合任务类型, 可为空
  entities.[N].enterprise_project_id
    string    企业项目id
  entities.[N].task_tag
    string    任务标签
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
