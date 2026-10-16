# BatchDeleteIpdIssue

批量删除工作项

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`DELETE /v1/ipdprojectservice/projects/{{project_id}}/issues/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --is_permanent_delete
    optional    boolean    query    是否永久删除
  --src_project_id
    optional    string    query    工作项的提出项目ID
  --[N]
    optional    array<string>    body    -
```

## 请求示例

1. 执行 `hcloud ProjectMan BatchDeleteIpdIssue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan BatchDeleteIpdIssue --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_permanent_delete": true,
    "src_project_id": "value"
  }
}
```

```bash
hcloud ProjectMan BatchDeleteIpdIssue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].success.[N].id
    string    **参数解释**：
    变更的工作项ID。
    **取值范围**：
    不涉及
  result.[N].success.[N].operator
    string    **参数解释**：
    工作项变更人ID。
    **取值范围**：
    不涉及
  result.[N].success.[N].state
    string    **参数解释**：
    工作项的作废标识，枚举类型。
    **取值范围**：
    - 正在工作：可正常操作的工作项
    - 作废：软删除后的工作项，可在回收站恢复
    - 删除：彻底删除后的工作项，无法恢复
  result.[N].success.[N].operate_time
    string    **参数解释**：
    工作项变更时间。
    **取值范围**：
    不涉及
  result.[N].failed.[N].id
    string    **参数解释**：
    变更的工作项ID。
    **取值范围**：
    不涉及
  result.[N].failed.[N].operator
    string    **参数解释**：
    工作项变更人ID。
    **取值范围**：
    不涉及
  result.[N].failed.[N].state
    string    **参数解释**：
    工作项的作废标识，枚举类型。
    **取值范围**：
    - 正在工作：可正常操作的工作项
    - 作废：软删除后的工作项，可在回收站恢复
    - 删除：彻底删除后的工作项，无法恢复
  result.[N].failed.[N].operate_time
    string    **参数解释**：
    工作项变更时间。
    **取值范围**：
    不涉及
  result.[N].undeleted_trees.[N].id
    string    **参数解释**：
    变更的工作项ID。
    **取值范围**：
    不涉及
  result.[N].undeleted_trees.[N].operator
    string    **参数解释**：
    工作项变更人ID。
    **取值范围**：
    不涉及
  result.[N].undeleted_trees.[N].state
    string    **参数解释**：
    工作项的作废标识，枚举类型。
    **取值范围**：
    - 正在工作：可正常操作的工作项
    - 作废：软删除后的工作项，可在回收站恢复
    - 删除：彻底删除后的工作项，无法恢复
  result.[N].undeleted_trees.[N].operate_time
    string    **参数解释**：
    工作项变更时间。
    **取值范围**：
    不涉及
  status
    string    **参数解释**：
    返回状态。
    **取值范围**：
    - success：响应成功
    - error：响应失败
  message
    string    **参数解释**：
    操作失败原因。
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "string",
  "result": [
    {
      "failed": [
        {
          "id": "957315051394478080",
          "operate_time": "1706607114000",
          "operator": "a360371833bf4c558f796fd707b44daf"
        }
      ],
      "success": [
        {
          "id": "957315051394478080",
          "operate_time": "1706607114000",
          "operator": "a360371833bf4c558f796fd707b44daf"
        }
      ],
      "undeleted_trees": [
        {
          "id": 956239067176935424,
          "operate_time": 1706009399000,
          "operator": "a360371833bf4c558f796fd707b44daf",
          "state": "作废"
        }
      ]
    }
  ],
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02174103",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
