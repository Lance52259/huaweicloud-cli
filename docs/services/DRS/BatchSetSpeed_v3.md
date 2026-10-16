# BatchSetSpeed

批量设置任务限速，任务创建成功后默认不限速。
- 限速：自定义的最大迁移速度，迁移过程中的迁移速度将不会超过该速度。
- 不限速：对迁移速度不进行限制，通常会最大化使用源数据库的出口带宽。该流速模式同时会对源数据库造成读消耗，消耗取决于源数据库的出口带宽。比如：源数据库的出口带宽为100MB/s，假设高速模式使用了80%带宽，则迁移对源数据库将造成80MB/s的读操作IO消耗。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/jobs/batch-limit-speed`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --speed_limits.[N].job_id
    required    string    body    任务ID。
  --speed_limits.[N].speed_limit.[N].begin
    required    string    body    开始限速时间, 此时间为UTC时间，开始时间为整时，若有分钟，则会忽略，格式为hh:mm，小时数为两位，例如：01:00。
  --speed_limits.[N].speed_limit.[N].end
    required    string    body    结束时间，此时间为UTC时间，输入必须为59分结尾，格式为hh:mm，例如：15:59。
  --speed_limits.[N].speed_limit.[N].speed
    required    string    body    限速，取值范围为1~9999，单位为MB/s。
  --speed_limits.[N].speed_limit.[N].is_utc
    optional    boolean    body    是否为UTC时间
```

## 请求示例

1. 执行 `hcloud DRS BatchSetSpeed/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchSetSpeed/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "speed_limits": [
      {
        "job_id": "value",
        "speed_limit": [
          {
            "begin": "value",
            "end": "value",
            "is_utc": true,
            "speed": "value"
          }
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchSetSpeed/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    
    返回的任务信息总数，表示本次修改成功返回的任务数量，与results数组的长度一致。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].id
    string    **参数解释**：
    
    任务ID，用于唯一标识一个数据复制任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  results.[N].status
    string    **参数解释**：
    
    任务修改操作的执行状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - success：成功
    - failed：失败
    
    **默认取值**：
    
    不涉及
  results.[N].error_code
    string    **参数解释**：
    
    错误码，当任务修改失败时返回的错误代码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    格式为DRS.XXXXXX。
    
    **默认取值**：
    
    不涉及
  results.[N].error_msg
    string    **参数解释**：
    
    错误详细信息，当任务修改失败时返回的具体错误描述。
    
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
  "count": 1,
  "results": [
    {
      "id": "efa2bd29-8780-494f-a2ee-188b003ejb11",
      "status": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
