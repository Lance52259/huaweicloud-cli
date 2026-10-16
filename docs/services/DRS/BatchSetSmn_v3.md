# BatchSetSmn

批量设置异常通知，已结束的任务不支持设置。
- 支持选择已有的SMN主题和手动输入手机号、邮箱两种方式，具体根据自己使用情况选择

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-set-smn`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --jobs.[N].engine_type
    required    string    body    引擎类型
  --jobs.[N].job_id
    required    string    body    任务ID
  --jobs.[N].status
    required    string    body    任务状态
    CREATING:创建中 - CREATE_FAILED:创建失败 - CONFIGURATION:配置中 - STARTJOBING:启动中 - WAITING_FOR_START:等待启动中 - START_JOB_FAILED:启动失败 - PAUSING:已暂停 - FULL_TRANSFER_STARTED:全量开始,灾备场景下为初始化 - FULL_TRANSFER_FAILED:全量失败,灾备场景下为初始化失败 - FULL_TRANSFER_COMPLETE:全量完成,灾备场景下为初始化完成 - INCRE_TRANSFER_STARTED:增量开始,灾备场景下为灾备中 - INCRE_TRANSFER_FAILED:增量失败,灾备场景下为灾备异常 - RELEASE_RESOURCE_STARTED:结束任务中 - RELEASE_RESOURCE_FAILED:结束任务失败 - RELEASE_RESOURCE_COMPLETE:已结束 - REBUILD_NODE_STARTED:故障恢复中 - REBUILD_NODE_FAILED:故障恢复失败 - CHANGE_JOB_STARTED:任务变更中 - CHANGE_JOB_FAILED:任务变更失败 - DELETED:已删除 - CHILD_TRANSFER_STARTING:再编辑子任务启动中 - CHILD_TRANSFER_STARTED:再编辑子任务迁移中 - CHILD_TRANSFER_COMPLETE:再编辑子任务迁移完成 - CHILD_TRANSFER_FAILED:再编辑子任务迁移失败 - RELEASE_CHILD_TRANSFER_STARTED:再编辑子任务结束中 - RELEASE_CHILD_TRANSFER_COMPLETE:再编辑子任务已结束 - NODE_UPGRADE_START:升级开始 - NODE_UPGRADE_COMPLETE:升级完成 - NODE_UPGRADE_FAILED:升级失败
  --alarm_notify_info.alarm_to_user
    optional    boolean    body    异常告警是否通知用户，不填默认为false
  --alarm_notify_info.delay_time
    optional    integer    body    订阅延迟时间
  --alarm_notify_info.rpo_delay
    optional    integer    body    rpo延迟时间
  --alarm_notify_info.rto_delay
    optional    integer    body    rto延迟时间
  --alarm_notify_info.subscriptions.[N].endpoints.[N]
    optional    array<string>    body    **参数解释**：
    
    手机号或者邮箱列表，用于接收异常告警通知的联系方式。
    
    **约束限制**：
    
    - 最多支持10个。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --alarm_notify_info.subscriptions.[N].protocol
    optional    string    body    **参数解释**：
    
    收件方式，指定异常告警的通知渠道。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - sms：短信
    - email：邮件
    
    **默认取值**：
    
    不涉及
  --alarm_notify_info.topic_urn
    optional    string    body    主题资源标识
```

## 请求示例

1. 执行 `hcloud DRS BatchSetSmn/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchSetSmn/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_notify_info": {
      "alarm_to_user": true,
      "delay_time": 1,
      "rpo_delay": 1,
      "rto_delay": 1,
      "subscriptions": [
        {
          "endpoints": [
            {}
          ],
          "protocol": "value"
        }
      ],
      "topic_urn": "value"
    },
    "jobs": [
      {
        "engine_type": "value",
        "job_id": "value",
        "status": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchSetSmn/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    任务ID
  results.[N].status
    string    状态
    取值：success，failed
  results.[N].error_code
    string    错误码
  results.[N].error_msg
    string    错误信息
  count
    integer    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "results": [
    {
      "id": "ed3723ca-d34a-42b0-9829-0baef12jb20b",
      "status": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
