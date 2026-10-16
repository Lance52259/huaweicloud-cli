# ListProjectModules

查询项目的模块列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/modules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    一次返回的数据,最小1,最大100
  --offset
    optional    integer    query    查询偏移量
```

## 请求示例

```bash
hcloud ProjectMan ListProjectModules --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    模块总数
  modules.[N].module_id
    integer    模块id
  modules.[N].module_name
    string    模块名称
  modules.[N].owner.user_id
    string    用户32位字符串id
  modules.[N].owner.user_num_id
    integer    用户数字id
  modules.[N].owner.user_name
    string    用户名称
  modules.[N].owner.nick_name
    string    用户昵称
  modules.[N].deepth
    integer    模块层级
  modules.[N].is_parent
    boolean    是否是父级，true 父模块， false 非父模块
  modules.[N].children.[N].module_id
    integer    模块id
  modules.[N].children.[N].module_name
    string    模块名称
  modules.[N].children.[N].owner.user_id
    string    用户32位字符串id
  modules.[N].children.[N].owner.user_num_id
    integer    用户数字id
  modules.[N].children.[N].owner.user_name
    string    用户名称
  modules.[N].children.[N].owner.nick_name
    string    用户昵称
  modules.[N].children.[N].deepth
    integer    模块层级
  modules.[N].children.[N].is_parent
    boolean    是否是父级，true 父模块， false 非父模块
  modules.[N].children.[N].parent_module_id
    integer    父模块id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"total\": 1,\n  \"modules\": [\n    {\n      \"module_id\": 1,\n      \"module_name\": \"demo\",\n      \"owner\": {\n        \"user_id\": \"09d75cde5180d4481f91c018e89cb8e2\",\n        \"user_num_id\": 4091,\n        \"user_name\": \"demo_user_name_06\",\n        \"nick_name\": \"demo\"\n      },\n      \"deepth\": 1,\n      \"is_parent\": true,\n      \"children\": [\n        {\n          \"module_id\": 1,\n          \"module_name\": \"demo\",\n          \"owner\": {\n            \"user_id\": \"09d75cde5180d4481f91c018e89cb8e2\",\n            \"user_num_id\": 4091,\n            \"user_name\": \"demo_user_name_06\",\n            \"nick_name\": \"demo\"\n          },\n          \"deepth\": 1,\n          \"is_parent\": true,\n          \"parent_module_id\": 1\n        }\n      ]\n    }\n  ]\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
