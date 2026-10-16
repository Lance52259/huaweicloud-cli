# BatchStartJobs

批量启动实时迁移、同步、灾备任务。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-starting`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文
    - zh-cn：中文
    
    **默认取值**：
    
    en-us
  --jobs.[N].job_id
    required    string    body    **参数解释**：
    
    迁移任务ID，用于唯一标识一个数据复制任务，在查询、修改、删除等操作中作为任务的识别凭证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].is_auto_create_compare
    optional    boolean    body    **参数解释**：
    
    是否在任务结束时自动创建对比任务，指定任务完成后是否自动触发数据对比以验证迁移一致性。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：自动创建对比任务
    - false：不自动创建对比任务
    
    **默认取值**：
    
    true
  --jobs.[N].is_only_init_task
    optional    boolean    body    **参数解释**：
    
    是否只初始化任务，指定启动任务时是否仅执行初始化而不启动数据迁移。
    
    **约束限制**：
    
    - 仅支持白名单用户使用，需要提交工单申请才能使用。
    
    **取值范围**：
    
    - true：只初始化任务
    - false：正常启动任务
    
    **默认取值**：
    
    false
  --jobs.[N].start_time
    optional    string    body    **参数解释**：
    
    任务启动时间，指定任务开始执行的时间，时间戳格式精确到毫秒。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及，取值为空代表立即启动
```

## 请求示例

1. 执行 `hcloud DRS BatchStartJobs/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchStartJobs/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {
        "is_auto_create_compare": true,
        "is_only_init_task": true,
        "job_id": "value",
        "start_time": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchStartJobs/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  results.[N].id
    string    **参数解释**：
    
    迁移任务ID，用于唯一标识一个数据复制任务，在查询、修改、删除等操作中作为任务的识别凭证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  results.[N].status
    string    **参数解释**：
    
    启动任务的操作状态，表示批量启动任务中单个任务的执行结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - success：启动成功
    - failed：启动失败
    
    **默认取值**：
    
    不涉及
  results.[N].error_code
    string    错误码。
  results.[N].error_msg
    string    错误信息。
  count
    integer    **参数解释**：
    
    返回的任务信息总数，表示本次批量启动操作返回的任务结果数量，与results数组的长度一致。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "count": 1,
  "results": [
    {
      "id": "140b5236-88ad-43c8-811c-1268453jb101",
      "status": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
