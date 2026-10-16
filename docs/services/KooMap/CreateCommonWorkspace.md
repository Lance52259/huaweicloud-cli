# CreateCommonWorkspace

该接口支持创建工作共享空间，便于对任务进行分类管理。一个租户创建的工作共享空间上限为500个，工作共享空间名称不能重复（大小写不敏感）。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_name
    required    string    body    工作共享空间名称。支持中文、英文、数字以及“_”字符，长度限制2~50个字符。
  --workspace_description
    optional    string    body    工作共享空间描述。支持中文、英文、数字以及“_”字符，长度限制200个字符以内。
```

## 请求示例

```bash
hcloud KooMap CreateCommonWorkspace --cli-profile=profileName --workspace_name=value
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
  "create_time": "2023-05-23T07:26:28Z",
  "creator": "xxxx",
  "latest_operator": "xxxx",
  "star": 0,
  "update_time": "2023-05-23T07:26:28Z",
  "workspace_description": "空间描述",
  "workspace_id": "3eceb0cb8b834f5bb0a66d4108c2067f",
  "workspace_name": "测试空间"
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
