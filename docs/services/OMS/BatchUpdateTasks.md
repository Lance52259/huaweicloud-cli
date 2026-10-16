# BatchUpdateTasks

批量更新迁移任务，可指定单个迁移任务组下所有的迁移任务或通过迁移任务ID来执行。

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/tasks/batch-update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth_policy.[N].end
    required    string    body    流量控制结束时间，格式为“hh:mm”。例如“12:03”表示12时03分。
  --bandwidth_policy.[N].max_bandwidth
    required    integer    body    时段内允许的最大流量带宽，单位Byte/s，取值范围为>= 1048576Byte/s（相当于1MB/s）且<=209715200Byte/s（相当于200MB/s）。
  --bandwidth_policy.[N].start
    required    string    body    流量控制开始时间，格式为“hh:mm”。例如“12:03”表示12时03分。
  --group_id
    optional    string    body    迁移任务组ID，表示批量更新该任务组下所有任务。
    group_id和ids为二选一参数，不可同时存在或同时缺失。
  --ids.[N]
    optional    array<integer>    body    迁移任务id数组，包含所有需要批量更新操作的任务id。
    group_id和ids为二选一参数，不可同时存在或同时缺失。
  --task_priority
    optional    string    body    任务优先级配置，存在高中低三个优先级档次，限制仅在等待中、已暂停、已失败的任务进行修改
    HIGH：高优先级
    MEDIUM：中优先级
    LOW：低优先级
```

## 请求示例

1. 执行 `hcloud OMS BatchUpdateTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OMS BatchUpdateTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth_policy": [
      {
        "end": "value",
        "max_bandwidth": 1,
        "start": "value"
      }
    ],
    "group_id": "value",
    "ids": [
      {}
    ],
    "task_priority": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OMS BatchUpdateTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
