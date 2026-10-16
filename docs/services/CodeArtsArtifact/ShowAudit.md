# ShowAudit

查询仓库或文件的审计日志信息

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/{{tenant_id}}/{{project_id}}/{{module}}/{{repo}}/audit`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --module
    required    string    path    模块
  --repo
    required    string    path    仓库id
  --tenant_id
    required    string    path    租户id
  --instance_id
    optional    string    query    实例id
  --page_num
    optional    integer    query    页码
  --page_size
    optional    integer    query    每页大小
  --user_id
    optional    string    query    用户id
```

## 请求示例

1. 执行 `hcloud CodeArtsArtifact ShowAudit --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact ShowAudit --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "module": "value",
    "project_id": "value",
    "repo": "value",
    "tenant_id": "value"
  },
  "query": {
    "instance_id": "value",
    "page_num": 1,
    "page_size": 1,
    "user_id": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact ShowAudit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    请求成功或失败状态。
    **取值范围**：
    - success：请求成功。
    - error：请求失败。
  trace_id
    string    **参数解释**：
    请求ID，当前请求唯一标识。
    **取值范围**：
    数字及中划线（-）组成的字符串。
  result.auditInfoList.[N].id
    string    **参数解释**：
    操作ID。
     **取值范围**：
    不涉及。id
  result.auditInfoList.[N].module
    string    **参数解释**：
    操作模块。
     **取值范围**：
    不涉及。
  result.auditInfoList.[N].operation
    string    **参数解释**：
    操作类型。
     **取值范围**：
    不涉及。
  result.auditInfoList.[N].time
    string    **参数解释**：
    操作时间。
     **取值范围**：
    不涉及。
  result.auditInfoList.[N].info
    string    **参数解释**：
    操作信息。
     **取值范围**：
    不涉及。
  result.auditInfoList.[N].data
    string    **参数解释**：
    操作数据。
     **取值范围**：
    不涉及。
  result.auditInfoList.[N].reason
    string    **参数解释**：
    原因。
     **取值范围**：
    不涉及。
  result.auditInfoList.[N].userAgent
    string    **参数解释**：
    操作人客户端类型。
     **取值范围**：
    不涉及。
  result.auditInfoList.[N].operator
    string    **参数解释**：
    操作人。
     **取值范围**：
    不涉及。
  result.auditInfoList.[N].operatorNickName
    string    **参数解释**：
    操作人名字。
     **取值范围**：
    不涉及。
  result.auditInfoList.[N].operatorTenantName
    string    **参数解释**：
    操作人租户名。
     **取值范围**：
    不涉及。
  result.auditInfoList.[N].ipSource
    string    **参数解释**：
    操作人IP地址。
     **取值范围**：
    不涉及。
  result.total
    integer    **参数解释**：
    审计日志条数。
     **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "auditInfoList": [
      {
        "data": "string",
        "id": "string",
        "info": "string",
        "ipSource": "string",
        "module": "string",
        "operation": "string",
        "operator": "string",
        "operatorNickName": "string",
        "operatorTenantName": "string",
        "reason": "string",
        "time": "string",
        "userAgent": "string"
      }
    ],
    "total": 0
  },
  "status": "success",
  "trace_id": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "status": "string",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
