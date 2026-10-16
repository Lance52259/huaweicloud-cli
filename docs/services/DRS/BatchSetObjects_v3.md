# BatchSetObjects

迁移之前，选择需要迁移的数据库或者表。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/jobs/batch-select-objects`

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
  --jobs.[N].job.[N].id
    optional    string    body    **参数解释**：
    
    数据库对象的标识，具体含义取决于object_type的取值。object_type为database时，为库名；object_type为table或view时，字段值参考请求示例。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].job.[N].object_alias_name
    optional    string    body    **参数解释**：
    
    数据库对象的别名，即映射后的新名称。
    
    **约束限制**：
    
    - 仅支持同步任务使用。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].job.[N].object_name
    optional    string    body    **参数解释**：
    
    数据库对象名称，可以是库名、表名或视图名。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].job.[N].object_type
    optional    string    body    **参数解释**：
    
    数据库对象的类型，用于标识迁移或同步对象是数据库、表、模式还是视图。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - database：数据库
    - table：表
    - schema：模式
    - view：视图
    
    **默认取值**：
    
    不涉及
  --jobs.[N].job.[N].parent_id
    optional    string    body    **参数解释**：
    
    数据库对象的父级标识，object_type为table或view时需要填写，为库名。
    
    **约束限制**：
    
    - object_type为table或view时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].job.[N].select
    optional    string    body    **参数解释**：
    
    是否选中该数据库对象进行迁移，用于控制对象级别的迁移选择。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：选中，该数据库对象会进行迁移
    - false：不选中，该数据库对象不会迁移
    - partial：部分选择，迁移库下面的部分表
    
    **默认取值**：
    
    false
  --jobs.[N].selected
    optional    boolean    body    **参数解释**：
    
    是否进行对象选择，决定是自定义选择迁移对象还是迁移全部对象。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：自定义迁移对象，需要通过job字段指定具体迁移对象
    - false：全部迁移，迁移源库所有对象
    
    **默认取值**：
    
    false
  --jobs.[N].sync_database
    optional    boolean    body    **参数解释**：
    
    是否库级同步，指定同步任务是否以库为粒度进行对象选择。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：库级同步
    - false：非库级同步
    
    **默认取值**：
    
    不涉及
```

## 请求示例

1. 执行 `hcloud DRS BatchSetObjects/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchSetObjects/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {
        "job": [
          {
            "id": "value",
            "object_alias_name": "value",
            "object_name": "value",
            "object_type": "value",
            "parent_id": "value",
            "select": "value"
          }
        ],
        "job_id": "value",
        "selected": true,
        "sync_database": true
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchSetObjects/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  all_counts
    integer    **参数解释**：
    
    批量对象选择操作的任务总数，表示本次请求中处理的对象选择任务总数量。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].job_id
    string    **参数解释**：
    
    迁移任务ID，用于唯一标识一个数据复制任务，在查询、修改、删除等操作中作为任务的识别凭证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  results.[N].status
    boolean    **参数解释**：
    
    对象选择任务是否成功的标志。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：对象选择成功
    - false：对象选择失败
    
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
  results.[N].error_msg
    string    **参数解释**：
    
    错误详细信息，当任务执行失败时返回的具体错误描述。
    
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
  "all_counts": 1,
  "results": [
    {
      "job_id": "4d700f6f-9a17-47e0-a7d6-1bc2155jb101",
      "status": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
