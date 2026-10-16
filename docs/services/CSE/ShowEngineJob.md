# ShowEngineJob

查询微服务引擎任务详情。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/enginemgr/engines/{{engine_id}}/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Enterprise-Project-ID
    optional    string    header    如果不带则默认企业项目为"default"，ID为"0"。
  --engine_id
    required    string    path    微服务引擎ID。
  --job_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud CSE ShowEngineJob --cli-profile=profileName --project_id=value --engine_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    任务ID
  engineId
    string    任务所属引擎ID
  type
    string    任务类型
  description
    string    任务描述
  status
    string    任务状态
  scheduling
    integer    任务是否正在执行，0表示不在执行，1表示执行中
  createUser
    string    任务创建者
  startTime
    integer    任务开始时间
  endTime
    integer    任务结束时间
  context
    string    任务执行上下文
  tasks.[N].taskName
    string    处理阶段名称
  tasks.[N].taskNames.[N]
    array<string>    当前处理阶段包含的处理步骤名称列表
  tasks.[N].status
    string    处理阶段状态
  tasks.[N].startTime
    integer    处理阶段开始时间
  tasks.[N].endTime
    integer    处理阶段结束时间
  tasks.[N].taskExecutorBrief.duration
    integer    子任务持续时长
  tasks.[N].taskExecutorBrief.description
    string    子任务描述
  tasks.[N].tasks.[N].jobId
    integer    子任务所属任务ID
  tasks.[N].tasks.[N].id
    integer    子任务ID，使用uuid
  tasks.[N].tasks.[N].type
    string    子任务的类型
  tasks.[N].tasks.[N].assigned
    string    子任务的执行者
  tasks.[N].tasks.[N].taskName
    string    子任务名称
  tasks.[N].tasks.[N].engineName
    string    子任务所属引擎名称
  tasks.[N].tasks.[N].taskOrder
    integer    子任务执行的顺序, 从小到大
  tasks.[N].tasks.[N].status
    string    子任务状态
  tasks.[N].tasks.[N].startTime
    integer    子任务开始时间
  tasks.[N].tasks.[N].endTime
    integer    子任务结束时间
  tasks.[N].tasks.[N].createTime
    integer    子任务创建时间
  tasks.[N].tasks.[N].updateTime
    integer    子任务更新时间
  tasks.[N].tasks.[N].timeout
    integer    子任务是否超时
  tasks.[N].tasks.[N].log
    string    子任务详细信息，执行过程中产生的辅助信息
  tasks.[N].tasks.[N].output
    string    子任务输出信息
  tasks.[N].tasks.[N].taskExecutorBrief.duration
    integer    子任务持续时长
  tasks.[N].tasks.[N].taskExecutorBrief.description
    string    子任务描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "context": "string",
  "createUser": "test",
  "description": "",
  "endTime": 1636540460230,
  "engineId": "ad76972c-a743-4770-859c-c98a680f4d98",
  "id": 12339,
  "scheduling": 0,
  "startTime": 1636540095901,
  "status": "Finished",
  "tasks": [
    {
      "endTime": 1636540110215,
      "startTime": 1636540100216,
      "status": "Finished",
      "taskExecutorBrief": {
        "description": "资源准备",
        "duration": 6000
      },
      "taskName": "resourcePrepare",
      "taskNames": [
        "TenantTaskExecutor"
      ],
      "tasks": [
        {
          "assigned": "string",
          "createTime": 1636540095910,
          "endTime": 1636540110215,
          "engineName": "test",
          "id": 89117,
          "jobId": 12339,
          "log": "string",
          "output": "{}",
          "startTime": 1636540100216,
          "status": "Init",
          "taskName": "TenantTaskExecutor",
          "taskOrder": 0,
          "taskexEcutorBrief": {
            "description": "租户处理",
            "duration": 6000
          },
          "timeout": -1,
          "type": "Create",
          "updateTime": 1636540110230
        }
      ]
    }
  ],
  "type": "Create"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
