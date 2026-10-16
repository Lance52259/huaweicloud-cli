# BatchCreateIssueSnapitems

为IPD工作项批量创建快照时，可调用此接口。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v1/ipdprojectservice/projects/{{project_id}}/baseline-snapshots/create/batch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issues.[N].id
    required    string    body    工作项ID。可以通过查询工作项列表或者查询树状工作项接口获取，响应消息体中的id字段的值就是工作项ID。 18~19个字符的数字字符串。
```

## 请求示例

```bash
hcloud ProjectMan BatchCreateIssueSnapitems --cli-profile=profileName --project_id=value --issues.[N].id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.success.[N].id
    string    快照ID。
  result.success.[N].title
    string    快照名称。创建时自动生成，工作项快照名称生成规则为：“工作项类型”+“ v” + “年”+“.”+“月”+“.”+“日”+“.”+“当日生成版本次数”。例如工作项类型为IR的工作项在2026年3月25日第一次打快照系统生成的快照名称为：IR v26.03.25.1。
  result.success.[N].category
    string    快照类型。工作项快照固定为：issue_snap_item。
  result.success.[N].issue_id
    string    快照的工作项ID。
  result.success.[N].created_by
    string    快照的创建人ID。
  result.success.[N].deletable
    boolean    快照是否可被删除。
  result.success.[N].errormsg
    string    创建快照失败的原因。
  result.failed.[N].id
    string    快照ID。
  result.failed.[N].title
    string    快照名称。创建时自动生成，工作项快照名称生成规则为：“工作项类型”+“ v” + “年”+“.”+“月”+“.”+“日”+“.”+“当日生成版本次数”。例如工作项类型为IR的工作项在2026年3月25日第一次打快照系统生成的快照名称为：IR v26.03.25.1。
  result.failed.[N].category
    string    快照类型。工作项快照固定为：issue_snap_item。
  result.failed.[N].issue_id
    string    快照的工作项ID。
  result.failed.[N].created_by
    string    快照的创建人ID。
  result.failed.[N].deletable
    boolean    快照是否可被删除。
  result.failed.[N].errormsg
    string    创建快照失败的原因。
  status
    string    返回状态。
  message
    string    失败原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "failed": [],
    "success": [
      {
        "category": "issue_snap_item",
        "created_by": "c533da3e53244b589e7175bb766859ac",
        "deletable": true,
        "id": "1243589930093629441",
        "issue_id": "1221849688798175233",
        "title": "IR v26.03.25.1"
      },
      {
        "category": "issue_snap_item",
        "created_by": "c533da3e53244b589e7175bb766859ac",
        "deletable": true,
        "id": "1243589930102018048",
        "issue_id": "1222557368042950656",
        "title": "SR v26.03.25.1"
      }
    ]
  }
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
