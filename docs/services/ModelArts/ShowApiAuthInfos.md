# ShowApiAuthInfos

获取指定的API与APP授权关系列表，API的认证方式必须是APP认证，管理员可以获取所有API的授权信息，普通用户只能获取自己有访问权限的服务下的API的授权信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/services/{{service_id}}/app-auth-apis/{{api_id}}/api-auths`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --api_id
    required    string    path    API编号。
  --service_id
    required    string    path    服务ID。
  --app_ids
    optional    array<string>    query    明文展示的app_id集合。
  --app_name
    optional    string    query    APP名称，支持模糊查找。
  --iphertext_enabled
    optional    boolean    query    是否明文展示appsecret。
  --limit
    optional    string    query    分页展示时，一页展示多少项。默认为1000。
  --offset
    optional    string    query    分页展示时，从第几页开始。默认为0。
  --order
    optional    string    query    返回的APP列表排序方式，可选值包括asc、desc。默认为asc。
  --show_only
    optional    string    query    APP信息。枚举值如下：
    - AUTH：只显示已授权的APP信息。
    - UNAUTH：只显示未授权的APP信息。
    默认为空，即显示全部可见的APP信息。
  --sort_by
    optional    string    query    返回的APP列表按何属性排序。枚举值如下：
    - app_name：应用名称。
    - created_at：应用创建时间。
    - updated_at：应用更新时间。
    默认为app_name。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. 执行 `hcloud ModelArts ShowApiAuthInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ShowApiAuthInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "api_id": "value",
    "project_id": "value",
    "service_id": "value"
  },
  "query": {
    "app_ids": [
      "value1"
    ],
    "app_name": "value",
    "iphertext_enabled": true,
    "limit": "value",
    "offset": "value",
    "order": "value",
    "show_only": "value",
    "sort_by": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ShowApiAuthInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  auths.[N].app.app_codes.[N]
    array<string>    APP Code列表，当APP类型为APIC时，此参数为空。
  auths.[N].app.app_id
    string    APP编号。
  auths.[N].app.app_key
    string    APP的key。
  auths.[N].app.app_name
    string    APP名称。
  auths.[N].app.app_remark
    string    APP描述，默认为空。不超过200个字符。
  auths.[N].app.app_secret
    string    APP密钥。
  auths.[N].app.app_type
    string    APP类型。枚举值如下：
    - APIC：该APP注册在roma connect网关上
    - APIG：该APP注册在共享API网关上
    - DEDICATE_APIG：该APP注册在专享API网关上
  auths.[N].app.bounded_api_count
    integer    APP绑定API数量。
  auths.[N].app.created_at
    integer    APP创建时间。
  auths.[N].app.project_id
    string    项目ID。
  auths.[N].app.updated_at
    integer    APP更新时间。
  auths.[N].app.user_id
    string    APP创建用户ID。
  auths.[N].authed
    boolean    API是否已授权给APP。
  count
    integer    查询到的授权信息数量。
  total_count
    integer    授权信息总数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auths": [
    {
      "app": {
        "app_codes": [
          "53a7c6de82be4671b93414adf98c1c507d5cef29fbdd48d88a4dddb668b0f0ad"
        ],
        "app_id": "fb1a9eadd87b48abbd74b8ba1755dffd",
        "app_key": "b11ae87581b04b5284aa92b0d4ae332c",
        "app_name": "app_13e0",
        "app_remark": "ds",
        "app_secret": "cb5d1b57368b4f129b635332a03bf0e3",
        "app_type": "APIG",
        "bounded_api_count": 28,
        "created_at": 1683173880900,
        "project_id": "04f258c84780d5a52f3bc00dc15aa5e7",
        "updated_at": 1700531228874,
        "user_id": "04f258c8fb00d42a1f65c00df88cc4dc"
      },
      "authed": true
    }
  ],
  "count": 1,
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
