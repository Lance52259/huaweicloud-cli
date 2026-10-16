# BatchDeleteBackup

批量删除手动备份。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/backups`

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
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --backup_ids.[N]
    required    array<string>    body    **参数解释**：
    
    需要删除的手动备份ID列表。
    通过调用备份管理[查询全量备份列表](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlBackupList.html)接口获取。
    
    **约束限制**：
    
     列表数量小于等于50。
    
    **取值范围**：
    
    不涉及。
    
     **默认取值**：
    
     不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB BatchDeleteBackup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB BatchDeleteBackup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "backup_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB BatchDeleteBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  failed_results.[N].backup_id
    string    **参数解释**：
    
    备份ID。
    
    **取值范围**：
    
    不涉及。
  failed_results.[N].error_code
    string    **参数解释**：
    
    提交任务异常时返回的编码。
    
    **取值范围**：
    
    不涉及。
  failed_results.[N].error_msg
    string    **参数解释**：
    
    提交任务异常时返回的描述信息。
    
    **取值范围**：
    
    不涉及。
  success_count
    integer    **参数解释**：
    
    删除成功的数量。
    
    **取值范围**：
    
    0-50。
  failed_count
    integer    **参数解释**：
    
    删除失败的数量。
    
    **取值范围**：
    
    0-50。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed_count": 2,
  "failed_results": [
    {
      "backup_id": "53ad33abe43976054br07",
      "error_code": "DBS.201204",
      "error_msg": "The backup type is not allowed."
    },
    {
      "backup_id": "63ad3439af9776054br07",
      "error_code": "DBS.201203",
      "error_msg": "The backup file does not exist."
    }
  ],
  "success_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
