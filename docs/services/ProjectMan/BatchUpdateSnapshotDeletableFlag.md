# BatchUpdateSnapshotDeletableFlag

批量更新快照的可删除标识状态。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v1/ipdprojectservice/projects/{{project_id}}/baseline-snapshots/deletions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --deletable
    required    boolean    body    是否为可删除标识。
  --ids.[N]
    required    array<string>    body    快照ID列表。通过接口查询工作项计划管理快照列表获取响应参数中的id字段。
```

## 请求示例

1. 执行 `hcloud ProjectMan BatchUpdateSnapshotDeletableFlag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan BatchUpdateSnapshotDeletableFlag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "deletable": true,
    "ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan BatchUpdateSnapshotDeletableFlag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    响应信息。
  code
    string    响应码。
  total_count
    integer    总数量。
  success_count
    integer    成功数量。
  failure_count
    integer    失败数量。
  failure_details.[N].snapshot_id
    string    快照ID。
  failure_details.[N].snapshot_title
    string    快照标题。
  failure_details.[N].failure_reason
    string    失败原因。
  failure_details.[N].error_code
    string    错误码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "200",
  "failure_count": 1,
  "failure_details": [
    {
      "error_code": "PM.02176625",
      "failure_reason": "快照版本不存在",
      "snapshot_id": "1240765858519490561",
      "snapshot_title": "快照标题"
    }
  ],
  "message": "success",
  "success_count": 1,
  "total_count": 2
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
