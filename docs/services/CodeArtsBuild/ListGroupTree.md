# ListGroupTree

查询分组树

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/{{project_id}}/group/tree`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CodeArtsBuild ListGroupTree --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].id
    string    分组编号
  result.[N].domain_id
    string    租户ID
  result.[N].project_id
    string    CodeArts项目ID。构建任务所在项目的ID。
  result.[N].name
    string    分组名称
  result.[N].parent_id
    string    父分组编号
  result.[N].path_id
    string    分组路径
  result.[N].ordinal
    integer    序数
  result.[N].create_user
    string    创建用户
  result.[N].update_user
    string    更新用户
  result.[N].create_time
    string    创建时间
  result.[N].update_time
    string    更新时间
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": [
    {
      "children": [
        {
          "children": null,
          "create_time": "2025-06-10T09:50:28+0800",
          "create_user": "devcloud_codeci_z00485259_02",
          "domain_id": "60021bab32fd450aa2cb89226f425e06",
          "id": "e2c52ec7654948c09e635697a4ffcb59",
          "name": "分组测试2225",
          "ordinal": 7,
          "parent_id": "b13c933bbc6f4d09a98ef09e4cc07e17",
          "path_id": "b13c933bbc6f4d09a98ef09e4cc07e17.e2c52ec7654948c09e635697a4ffcb59",
          "project_id": "923785f9674548259144259077bc6a98",
          "update_time": null,
          "update_user": null
        },
        {
          "children": null,
          "create_time": "2025-06-09T02:55:39+0800",
          "create_user": "devcloud_codeci_z00485259_02",
          "domain_id": "60021bab32fd450aa2cb89226f425e06",
          "id": "70e158b6054e442893d7f5a79d34ce61",
          "name": "新建分组237",
          "ordinal": 6,
          "parent_id": "b13c933bbc6f4d09a98ef09e4cc07e17",
          "path_id": "b13c933bbc6f4d09a98ef09e4cc07e17.70e158b6054e442893d7f5a79d34ce61",
          "project_id": "923785f9674548259144259077bc6a98",
          "update_time": "2025-06-09T02:58:36+0800",
          "update_user": "devcloud_codeci_z00485259_02"
        }
      ],
      "create_time": "2025-06-05T07:06:50+0800",
      "create_user": "devcloud_codeci_z00485259_02",
      "domain_id": "60021bab32fd450aa2cb89226f425e06",
      "id": "b13c933bbc6f4d09a98ef09e4cc07e17",
      "name": "新建分组-2160794",
      "ordinal": 0,
      "parent_id": null,
      "path_id": "b13c933bbc6f4d09a98ef09e4cc07e17",
      "project_id": "923785f9674548259144259077bc6a98",
      "update_time": null,
      "update_user": null
    }
  ],
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
