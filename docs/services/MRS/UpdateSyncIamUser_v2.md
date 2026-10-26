# UpdateSyncIamUser

将IAM用户和用户组同步到manager，指定用户的情况下，会将该用户关联的IAM用户组也同步到manager。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters/{{cluster_id}}/iam-sync-user`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud MRS UpdateSyncIamUser/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS UpdateSyncIamUser/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MRS UpdateSyncIamUser/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
