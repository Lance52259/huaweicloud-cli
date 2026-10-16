# BatchCheckJobs

批量预检查，校验是否可进行迁移。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-precheck`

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
  --jobs.[N].precheck_mode
    required    string    body    **参数解释**：
    
    预检查模式，指定执行预检查的场景类型。请按照任务对应的状态传值，否则可能导致预检查失败，影响任务启动。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - forStartJob：任务配置中首次启动时预检查
    - forRetryJob：任务增量中编辑对象后预检查，或任务失败后重试时预检查
    
    **默认取值**：
    
    不涉及
```

## 请求示例

```bash
hcloud DRS BatchCheckJobs/v3 --cli-profile=profileName --project_id=value --jobs.[N].job_id=value --jobs.[N].precheck_mode=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    **参数解释**：
    
    任务ID，用于唯一标识一个数据复制任务，在查询、修改、删除等操作中作为任务的识别凭证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  results.[N].precheck_id
    string    **参数解释**：
    
    预检查后返回的ID，可用于查询预检查结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  results.[N].status
    string    **参数解释**：
    
    预检查结果状态，表示预检查是否通过。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - success：预检查成功
    - failed：预检查失败
    
    **默认取值**：
    
    不涉及
  results.[N].error_code
    string    **参数解释**：
    
    错误码，当预检查失败时返回的错误代码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    格式为DRS.XXXXXX。
    
    **默认取值**：
    
    不涉及
  results.[N].error_msg
    string    **参数解释**：
    
    错误详细信息，当预检查失败时返回的具体错误描述。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  count
    integer    **参数解释**：
    
    返回的预检查结果总数，与results数组的长度一致。
    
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
      "id": "140b5236-88ad-43c8-811c-1268453jb101",
      "precheck_id": "140b5236-88ad-43c8-811c-1268453jb101",
      "status": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
