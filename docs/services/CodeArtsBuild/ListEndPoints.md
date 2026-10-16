# ListEndPoints

查询私有依赖仓库列表

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/{{project_id}}/nexus`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示的条目数量，limit小于等于100
  --offset
    optional    integer    query    **参数解释**：
    分页页码，表示从此页开始查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能使用数字，大于等于0。
```

## 请求示例

```bash
hcloud CodeArtsBuild ListEndPoints --cli-profile=profileName --project_id=value --limit=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.endpoints.[N].authorization.parameters
    object    参数
  result.endpoints.[N].authorization.scheme
    object    计划
  result.endpoints.[N].uuid
    string    uuid
  result.endpoints.[N].url
    string    访问地址
  result.endpoints.[N].name
    string    名称
  result.endpoints.[N].project_uuid
    string    项目uuid
  result.endpoints.[N].region_name
    string    区域名称
  result.endpoints.[N].data
    object    数据
  result.endpoints.[N].module_id
    string    模块id
  result.endpoints.[N].created_by.username
    string    创建者用户名
  result.endpoints.[N].created_by.user_id
    string    创建者用户id
  result.total
    integer    **参数解释**：
    返回数据量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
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
  "result": {
    "endpoints": [
      {
        "authorization": {
          "parameters": null,
          "scheme": null
        },
        "created_by": {
          "user_id": "ae22fd035f354cfa8d82a3f1c8940446",
          "username": "devcloud_codeci_z00485259_02"
        },
        "data": null,
        "module_id": "devcloud2018.codeci_endpoint_nexus.nexusEndpoint",
        "name": "test2",
        "project_uuid": "b4d3971c3988463b865f6f920846149e",
        "region_name": "cn-north-7",
        "url": "https://www.huaweicloud.com/",
        "uuid": "f411faccc648483a8cbb0efb63fc1b83"
      },
      {
        "authorization": {
          "parameters": null,
          "scheme": null
        },
        "created_by": {
          "user_id": "ae22fd035f354cfa8d82a3f1c8940446",
          "username": "devcloud_codeci_z00485259_02"
        },
        "data": null,
        "module_id": "devcloud2018.codeci_endpoint_nexus.nexusEndpoint",
        "name": "test1",
        "project_uuid": "b4d3971c3988463b865f6f920846149e",
        "region_name": "cn-north-7",
        "url": "https://www.huaweicloud.com/",
        "uuid": "80101f3900f84b82855c81c4474c8969"
      }
    ],
    "total": 2
  },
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
