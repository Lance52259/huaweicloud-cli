# AssociateIssues

支持动态关联或取消工作项间的父子层级及其他关联关系，用户可以根据不同的参数明确是关联或者取消，也可以根据参数明确关联的类型，比如关联父、子工作项或者关联其他工作项。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v2/ipdprojectservice/projects/{{project_id}}/issues/{{issue_id}}/associated-item`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    path    工作项唯一ID。可以通过查询工作项列表或者查询树状工作项接口获取，响应消息体中的id字段的值就是工作项ID。
  --dst_domain_id
    required    string    query    目标项目的32位UUID，项目唯一标识。通过查询IPD项目列表获取，响应消息体中的id字段的值就是项目ID。非跨项目场景，与请求路径中的project_id一致。
  --associate_issue_type
    required    string    body    关联项类型编码。
  --associated_ids
    required    string    body    关联的工作项ID，多个ID使用逗号分割。可以通过查询工作项列表或者查询树状工作项接口获取，响应消息体中的id字段的值就是工作项ID。 当link_field_code=link时，最多支持关联500个工作项ID，其他场景最多支持50个工作项ID。
  --operation_flag
    required    integer    body    操作类型标记位。
  --source_issue_type
    required    string    body    当前工作项类型编码。
  --is_replace
    optional    boolean    body    是否使用替换模式。默认为false，追加关联项。如果为true，则会删除原有的关联项，替换为本次关联的工作项。
  --link_field_code
    optional    string    body    关联字段的字段编码。
```

## 请求示例

1. 执行 `hcloud ProjectMan AssociateIssues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan AssociateIssues --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "associate_issue_type": "value",
    "associated_ids": "value",
    "is_replace": true,
    "link_field_code": "value",
    "operation_flag": 1,
    "source_issue_type": "value"
  },
  "path": {
    "issue_id": "value",
    "project_id": "value"
  },
  "query": {
    "dst_domain_id": "value"
  }
}
```

```bash
hcloud ProjectMan AssociateIssues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].status
    string    响应状态。
  [N].message
    string    关联失败的原因。
  [N].result.{*}.[N].issue_id
    string    关联的工作项ID，多个ID使用逗号分割。
  [N].result.{*}.[N].fail_msg
    string    失败原因。
  [N].result.{*}.[N].operation_flag
    integer    操作类型标记位。
  [N].result.{*}.[N].modified_date
    integer    修改日期。
  [N].result.{*}.[N].modified_by
    string    修改人。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "",
  "result": {
    "fail": [],
    "success": [
      {
        "issue_id": "1210999503448743936",
        "modified_by": "a360371833bf4c558f796fd707b44daf",
        "modified_date": "1767085429225",
        "operation_flag": 0
      }
    ]
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02176410",
  "error_msg": "关联的工作项已不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
