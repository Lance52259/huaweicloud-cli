# BatchSetDefiner

批量设置Definer迁移是否迁移到到该用户下。
- 选择是：迁移后，所有源数据库对象的Definer都会迁移至该用户下，其他用户需要授权后才具有数据库对象权限。
- 选择否：迁移后，将保持源数据库对象Definer定义不变，选择此选项，需要配合下一步用户权限迁移功能，将源数据库的用户全部迁移，这样才能保持源数据库的权限体系完全不变。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-replace-definer`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --jobs.[N].job_id
    required    string    body    任务id
  --jobs.[N].replace_definer
    required    boolean    body    是否使用目标库的用户替换掉definer
```

## 请求示例

```bash
hcloud DRS BatchSetDefiner/v3 --cli-profile=profileName --project_id=value --jobs.[N].job_id=value --jobs.[N].replace_definer=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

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

### 成功响应示例（HTTP 202）

```json
{
  "count": 1,
  "results": [
    {
      "id": "7c685701-bfb5-4bb9-89f1-d0567f5jb502",
      "status": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
