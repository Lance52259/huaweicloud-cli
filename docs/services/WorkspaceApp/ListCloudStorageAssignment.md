# ListCloudStorageAssignment

查询个人文件夹列表。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-storages/actions/list-folders`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --claim_mode
    required    string    query    存储声明的类型,目前只支持USER,后面可以拓展。
    * `USER` -  个人文件夹
    * `SHARE` -  共享文件夹
  --storage_id
    required    string    query    WKS存储ID。
  --attach
    optional    string    query    被分配的个体或组的名称，当传attach_names时，本字段不生效。
  --attach_names
    optional    array<string>    query    被分配的个体或组的名称。
  --capacity_filter
    optional    string    query    是否查询容量过滤：
    - true : 是。
    - false: 否。
  --limit
    optional    integer    query    单次查询的大小[1-100]。
  --offset
    optional    integer    query    查询的偏移量。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListCloudStorageAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListCloudStorageAssignment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "attach": "value",
    "attach_names": [
      "value1"
    ],
    "capacity_filter": "value",
    "claim_mode": "value",
    "limit": 1,
    "offset": 1,
    "storage_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListCloudStorageAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].cloud_storage_assignment_id
    string    id。
  items.[N].attach_name
    string    用户名称(单位/B)。
  items.[N].used_quota
    integer    已用容量(单位/B)。
  items.[N].quota
    integer    总容量(单位/B)。
  items.[N].create_time
    string    添加时间。
  items.[N].action_put
    boolean    云存储于本地设备的权限，上传：
    true : 允许上传。
    false: 不允许上传。
  items.[N].action_get
    boolean    云存储于本地设备的权限，下载：
    true : 允许下载。
    false: 不允许下载。
  items.[N].roam_action_put
    boolean    云存储于云桌面/云应用权限，上传：
    true : 允许上传。
    false: 不允许上传。
  items.[N].roam_action_get
    boolean    云存储于云桌面/云应用权限，下载：
    true : 允许下载。
    false: 不允许下载。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {}
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
