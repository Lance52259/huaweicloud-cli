# BatchListJobStatus

根据任务ID批量查询任务状态。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-status`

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
  --jobs.[N]
    required    array<string>    body    **参数解释**：
    
    任务ID，用于唯一标识一个数据复制任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  --page_req.cur_page
    optional    integer    body    **参数解释**：
    
    当前页码，用于分页查询时指定返回第几页的数据。填0可获取全部数据项。
    
    **约束限制**：
    
    - 当per_page填0时，cur_page只能填0或1。
    - 不能超过传入jobID数量除每页任务数量的最大页。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    1
  --page_req.per_page
    optional    integer    body    **参数解释**：
    
    每页返回的记录数，用于分页查询时控制每页数据量。填0可获取全部数据项。
    
    **约束限制**：
    
    - 填0时，cur_page只能填0或1。
    
    **取值范围**：
    
    0-100。
    
    **默认取值**：
    
    5
```

## 请求示例

1. 执行 `hcloud DRS BatchListJobStatus/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchListJobStatus/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {}
    ],
    "page_req": {
      "cur_page": 1,
      "per_page": 1
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchListJobStatus/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    **参数解释**：
    
    任务ID，用于标识查询结果对应的任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].status
    string    **参数解释**：
    
    任务当前运行状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATING：创建中
    - CREATE_FAILED：创建失败
    - CONFIGURATION：配置中
    - STARTJOBING：启动中
    - WAITING_FOR_START：等待启动中
    - START_JOB_FAILED：启动失败
    - PAUSING：已暂停
    - FULL_TRANSFER_STARTED：全量开始，灾备场景下为初始化
    - FULL_TRANSFER_FAILED：全量失败，灾备场景下为初始化失败
    - FULL_TRANSFER_COMPLETE：全量完成，灾备场景下为初始化完成
    - INCRE_TRANSFER_STARTED：增量开始，灾备场景下为灾备中
    - INCRE_TRANSFER_FAILED：增量失败，灾备场景下为灾备异常
    - RELEASE_RESOURCE_STARTED：结束任务中
    - RELEASE_RESOURCE_FAILED：结束任务失败
    - RELEASE_RESOURCE_COMPLETE：已结束
    - REBUILD_NODE_STARTED：故障恢复中
    - REBUILD_NODE_FAILED：故障恢复失败
    - CHANGE_JOB_STARTED：任务变更中
    - CHANGE_JOB_FAILED：任务变更失败
    - DELETED：已删除
    - CHILD_TRANSFER_STARTING：再编辑子任务启动中
    - CHILD_TRANSFER_STARTED：再编辑子任务迁移中
    - CHILD_TRANSFER_COMPLETE：再编辑子任务迁移完成
    - CHILD_TRANSFER_FAILED：再编辑子任务迁移失败
    - RELEASE_CHILD_TRANSFER_STARTED：再编辑子任务结束中
    - RELEASE_CHILD_TRANSFER_COMPLETE：再编辑子任务已结束
    - NODE_UPGRADE_START：升级开始
    - NODE_UPGRADE_COMPLETE：升级完成
    - NODE_UPGRADE_FAILED：升级失败
    
    **默认取值**：
    
    不涉及
  results.[N].error_code
    string    **参数解释**：
    
    错误码，当任务报错时返回的错误代码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    格式为DRS.XXXXXX。
    
    **默认取值**：
    
    不涉及
  results.[N].error_message
    string    **参数解释**：
    
    错误详细信息，当任务执行失败时返回的具体错误描述。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  count
    integer    **参数解释**：
    
    返回的任务信息总数，表示本次查询成功返回的任务数量，与results数组的长度一致。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "results": [
    {
      "id": "9a470239-2308-4bb5-a6bc-1040402fjb21",
      "status": "INCRE_TRANSFER_STARTED"
    },
    {
      "id": "dc67695a-ee3e-49b8-a022-a099bd81jb21",
      "status": "INCRE_TRANSFER_FAILED"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
