# BatchDeleteJobs

批量结束任务或删除实时迁移、实时同步、实时灾备任务。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/jobs/batch-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --jobs.[N].delete_type
    required    string    body    **参数解释**：
    
    批量结束或删除任务的操作类型，指定对任务执行结束还是删除操作。
    
    **约束限制**：
    
    包年/包月任务需要先手动退订，然后delete_type参数设置为delete调用该接口删除任务。
    
    **取值范围**：
    
    - terminate：结束任务
    - force_terminate：强制结束任务
    - delete：删除任务
    - roll_back_upgrade_active_standby：转主备任务回滚
    
    **默认取值**：
    
    不涉及
  --jobs.[N].job_id
    required    string    body    **参数解释**：
    
    任务ID，用于唯一标识需要结束或删除的数据复制任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].is_show_breakpoint_position
    optional    boolean    body    **参数解释**：
    
    MySQL为源的数据复制任务，结束任务时是否展示断点信息。
    
    **约束限制**：
    
    仅MySQL为源的实时迁移、实时同步、实时灾备任务适用。
    
    **取值范围**：
    
    - true：展示断点信息
    - false：不展示断点信息
    
    **默认取值**：
    
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS BatchDeleteJobs/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchDeleteJobs/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "jobs": [
      {
        "delete_type": "terminate",
        "is_show_breakpoint_position": true,
        "job_id": "c6053cbc-75ac-434e-8a32-9d8950b7jb11"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS BatchDeleteJobs/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  results.[N].id
    string    **参数解释**：
    
    结束或删除操作的任务ID，用于标识该操作结果对应的任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  results.[N].status
    string    **参数解释**：
    
    批量结束或删除操作的任务执行结果状态，表示该任务的操作是否成功。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - success：操作成功
    - failed：操作失败
    
    **默认取值**：
    
    不涉及
  results.[N].error_code
    string    **参数解释**：
    
    错误码，当任务操作失败时返回的错误代码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    格式为DRS.XXXXXX。
    
    **默认取值**：
    
    不涉及
  results.[N].error_msg
    string    **参数解释**：
    
    错误详细信息，当任务操作失败时返回的具体错误描述。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  count
    integer    **参数解释**：
    
    批量结束或删除任务的结果总数，与results数组的长度一致。
    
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
  "count": 2,
  "results": [
    {
      "id": "4c6ac8c0-2f51-426a-97b2-cb2c668jb201",
      "status": "success"
    },
    {
      "error_code": "DRS.M01504",
      "error_msg": "Another operation is being performed on the migration task or the migration task is abnormal. Try again later.",
      "id": "6211d20d-0006-41da-836e-db3301ajb20b",
      "status": "failed"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
