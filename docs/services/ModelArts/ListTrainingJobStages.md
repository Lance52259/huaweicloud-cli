# ListTrainingJobStages

获取训练作业流程阶段信息列表接口用于获取ModelArts平台上指定训练作业的流程阶段信息列表。
该接口适用于以下场景：当用户需要查看特定训练作业的流程阶段记录时，可以通过此接口获取阶段信息列表。使用该接口的前提条件是用户已知训练作业ID，并具有查看阶段信息列表的权限。查询操作完成后，平台将返回包含训练作业的阶段信息记录。若训练作业ID不存在或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/stages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --training_job_id
    required    string    path    **参数解释**：训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ListTrainingJobStages --cli-profile=profileName --project_id=value --training_job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**：总条数。
    **取值范围**：不涉及。
  running_records.[N].record_order
    integer    **参数解释**：阶段记录序号，顺序递增，最大序号记录为当前最新记录。 
    **取值范围**：不涉及。
  running_records.[N].stages.[N].job_id
    string    **参数解释**：作业ID。
    **取值范围**：不涉及。
  running_records.[N].stages.[N].name
    string    **参数解释**：主阶段名称。 
    **取值范围**：
    - scheduling：作业调度
    - preparing：环境准备
    - running：作业运行
    - end：作业结束
  running_records.[N].stages.[N].en_message
    string    **参数解释**：主阶段英文描述信息。 
    **取值范围**：不涉及。
  running_records.[N].stages.[N].zh_message
    string    **参数解释**：主阶段中文描述信息。 
    **取值范围**：不涉及。
  running_records.[N].stages.[N].start_time
    string    **参数解释**：主阶段开始时间。 
    **取值范围**：不涉及。
  running_records.[N].stages.[N].end_time
    string    **参数解释**：主阶段结束时间。 
    **取值范围**：不涉及。
  running_records.[N].stages.[N].stage_order
    integer    **参数解释**：主阶段序号。
    **取值范围**：[1,4]。
  running_records.[N].stages.[N].sub_stages.[N].name
    string    **参数解释**：子阶段名称。 
    **取值范围**：不涉及。
  running_records.[N].stages.[N].sub_stages.[N].en_message
    string    **参数解释**：子阶段英文描述信息。 
    **取值范围**：不涉及。
  running_records.[N].stages.[N].sub_stages.[N].zh_message
    string    **参数解释**：子阶段中文描述信息。 
    **取值范围**：不涉及。
  running_records.[N].stages.[N].sub_stages.[N].create_time
    string    **参数解释**：子阶段开始时间。 
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "running_records": [
    {
      "record_order": 1,
      "stages": [
        {
          "en_message": "Job Scheduling",
          "end_time": "2025-07-05T16:10:11+08:00",
          "job_id": "a3d68d17-4185-4057-913c-65052cf15262",
          "name": "scheduling",
          "stage_order": 1,
          "start_time": "2025-07-05T16:10:06+08:00",
          "sub_stages": [
            {
              "create_time": "2025-07-05T16:10:06+08:00",
              "en_message": "Job created",
              "name": "JobSchedulingCreated",
              "zh_message": "作业创建成功"
            },
            {
              "create_time": "2025-07-05T16:10:10.596151+08:00",
              "en_message": "Job resource is Queuing",
              "name": "JobSchedulingOSQueuing",
              "zh_message": "作业资源池调度中"
            },
            {
              "create_time": "2025-07-05T16:10:11+08:00",
              "en_message": "Volcano job scheduled",
              "name": "JobSchedulingCompleted",
              "zh_message": "volcano job调度成功"
            },
            {
              "create_time": "2025-07-05T16:10:11.717826+08:00",
              "en_message": "Volcano job created",
              "name": "JobSchedulingQueuing",
              "zh_message": "volcano job创建成功"
            }
          ],
          "zh_message": "作业调度"
        },
        {
          "en_message": "Environment Preparing",
          "end_time": "2025-07-05T16:10:37.612406+08:00",
          "job_id": "a3d68d17-4185-4057-913c-65052cf15262",
          "name": "preparing",
          "stage_order": 2,
          "start_time": "2025-07-05T16:10:11+08:00",
          "sub_stages": [
            {
              "create_time": "2025-07-05T16:10:11+08:00",
              "en_message": "job environment is starting to prepare",
              "name": "JobPreparingStart",
              "zh_message": "作业环境开始准备"
            },
            {
              "create_time": "2025-07-05T16:10:27+08:00",
              "en_message": "job initializing environment is checking",
              "name": "JobPreparingEnvCheck",
              "zh_message": "初始化环境预检中"
            },
            {
              "create_time": "2025-07-05T16:10:31+08:00",
              "en_message": "code is downloading",
              "name": "JobPreparingCodeDownloading",
              "zh_message": "训练代码下载中"
            },
            {
              "create_time": "2025-07-05T16:10:37.612406+08:00",
              "en_message": "job environment completed",
              "name": "JobPreparingCompleted",
              "zh_message": "作业环境准备完成"
            }
          ],
          "zh_message": "环境准备"
        },
        {
          "en_message": "Job Running",
          "end_time": "2025-07-05T16:12:27.317809+08:00",
          "job_id": "a3d68d17-4185-4057-913c-65052cf15262",
          "name": "running",
          "stage_order": 3,
          "start_time": "2025-07-05T16:10:37.612406+08:00",
          "sub_stages": [
            {
              "create_time": "2025-07-05T16:10:37.612406+08:00",
              "en_message": "job is running",
              "name": "JobRunningStart",
              "zh_message": "作业运行中"
            },
            {
              "create_time": "2025-07-05T16:10:39+08:00",
              "en_message": "training process is starting",
              "name": "JobRunningTrainingStart",
              "zh_message": "训练进程开始启动"
            },
            {
              "create_time": "2025-07-05T16:12:22+08:00",
              "en_message": "training process completed",
              "name": "JobRunningCompleted",
              "zh_message": "训练进程执行完成"
            }
          ],
          "zh_message": "作业运行"
        },
        {
          "en_message": "Job End",
          "end_time": "2025-07-05T16:12:27.317809+08:00",
          "job_id": "a3d68d17-4185-4057-913c-65052cf15262",
          "name": "end",
          "stage_order": 4,
          "start_time": "2025-07-05T16:12:27.317809+08:00",
          "sub_stages": [
            {
              "create_time": "2025-07-05T16:12:27.317809+08:00",
              "en_message": "Job end, status: Completed",
              "name": "JobEnd",
              "zh_message": "作业结束，运行状态：Completed"
            }
          ],
          "zh_message": "作业结束"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
