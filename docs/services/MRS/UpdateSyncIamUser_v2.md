# UpdateSyncIamUser

将IAM用户和用户组同步到manager，指定用户的情况下，会将该用户关联的IAM用户组也同步到manager。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters/{{cluster_id}}/iam-sync-user`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
  --group_names.[N]
    optional    array<string>    body    指定同步的IAM用户组。
  --is_all_sync
    optional    boolean    body    是否是全量同步。true为全量同步，false为指定用户、用户组同步。默认值为false。
  --user_names.[N]
    optional    array<string>    body    指定同步的IAM用户。
```

## 请求示例

1. 执行 `hcloud MRS UpdateSyncIamUser/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS UpdateSyncIamUser/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "group_names": [
      {}
    ],
    "is_all_sync": true,
    "user_names": [
      {}
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS UpdateSyncIamUser/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  state
    string    请求下发的结果
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "state": "synchronizing"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
