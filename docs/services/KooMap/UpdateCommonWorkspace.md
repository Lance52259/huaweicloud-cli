# UpdateCommonWorkspace

该接口用于工作共享空间信息的更新。可以更新的内容包括：

- 工作共享空间名称。
- 工作共享空间描述。
- 工作共享空间是否置顶显示（不超过4个工作空间）。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`PUT /v1/workspaces/{{workspace_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    工作共享空间ID。
  --star
    optional    integer    body    工作共享空间是否置顶显示（最多可置顶4个）。
  --workspace_description
    optional    string    body    工作共享空间描述。支持中文、英文、数字以及“_”字符，长度限制200个字符以内。
  --workspace_name
    optional    string    body    工作共享空间名称。支持中文、英文、数字以及“_”字符，长度限制2~50个字符。
```

## 请求示例

1. 执行 `hcloud KooMap UpdateCommonWorkspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap UpdateCommonWorkspace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "star": 1,
    "workspace_description": "value",
    "workspace_name": "value"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

```bash
hcloud KooMap UpdateCommonWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workspace_id
    string    工作共享空间ID。
  workspace_name
    string    工作共享空间名称。
  workspace_description
    string    工作共享空间描述。
  tenant_domain_id
    string    IAM租户账号domain ID。
  creator
    string    创建人。
  latest_operator
    string    最近修改人。
  create_time
    string    创建时间。返回UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  update_time
    string    更新时间。返回UTC时间格式字符串，格式为yyyy-MM-dd'T'HH:mm:ss'Z'。
  star
    integer    工作共享空间是否置顶显示（最多可置顶4个）。
  can_delete
    boolean    工作共享空间是否允许删除标志位。当工作共享空间置顶显示或者该空间下存在任务时，取值为“true”，表示不可以删除。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "can_delete": false,
  "create_time": "2023-05-26T07:30:10Z",
  "creator": "xxxx",
  "latest_operator": "xxxx",
  "star": 1,
  "tenant_domain_id": "xxxx",
  "update_time": "2023-05-26T07:34:27Z",
  "workspace_description": "测试空间描述",
  "workspace_id": "44eb5d869258451595f15dd26ee0xxxx",
  "workspace_name": "测试空间2"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
