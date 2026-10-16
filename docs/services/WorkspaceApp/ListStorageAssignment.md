# ListStorageAssignment

查询个人存储目录。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/persistent-storages/actions/list-attachments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --claim_mode
    required    string    query    存储声明的类型，claim_mode为share时，storage_claim_id必填。
    * `USER` -  用户目录
    * `SHARE` - 共享目录
  --storage_id
    required    string    query    WKS存储ID。
  --attach
    optional    string    query    成员。
  --attach_type
    optional    string    query    关联对象类型：
    * `USER` -  用户
    * `USER_GROUP` - 用户组
  --limit
    optional    integer    query    单次查询的大小[1-100]。
  --offset
    optional    integer    query    查询的偏移量。
  --storage_claim_id
    optional    string    query    WKS存储目录声明ID。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListStorageAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListStorageAssignment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "attach": "value",
    "attach_type": "value",
    "claim_mode": "value",
    "limit": 1,
    "offset": 1,
    "storage_claim_id": "value",
    "storage_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListStorageAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N]
    array<string>    存储声明关联作用对象。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "items": [
    {
      "attachment": {
        "attach": "USER001***@local.com",
        "attach_type": "USER"
      },
      "claim_mode": "SHARE",
      "delimiter": "/",
      "folder_path": "shares/video/",
      "policy_statement": {
        "actions": [
          "GetObject"
        ],
        "policy_statement_id": "xxxxx-xxx-xx"
      },
      "storage_claim_id": 544959151881584640,
      "storage_metadata": {
        "export_location": "https://sfs3.cn-north-xx.myhuaweicloud.com:443",
        "name": "sfs-tmp",
        "region": "cn-north-5",
        "storage_class": "sfs",
        "storage_handle": "sfs-tmp"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
