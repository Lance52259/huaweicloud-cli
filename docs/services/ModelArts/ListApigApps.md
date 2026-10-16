# ListApigApps

获取APIG APP基本信息列表，用户只能获取自己创建的APP信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-auth/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_ids
    optional    array<string>    query    需要明文展示的app_id集合。
  --app_name
    optional    string    query    APP名称。
  --iphertext_enabled
    optional    boolean    query    是否明文展示appsecret。
  --limit
    optional    string    query    分页展示时，一页展示多少项。默认为1000。
  --offset
    optional    string    query    分页展示时，从第几页开始。默认为0。
  --order
    optional    string    query    返回的APP列表排序方式，可选值包括asc、desc。默认为asc。
  --sort_by
    optional    string    query    返回的APP列表按何属性排序，可选值包括app_name、created_at、updated_at。默认为name。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. 执行 `hcloud ModelArts ListApigApps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListApigApps --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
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
    "sort_by": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ListApigApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apps.[N].app_codes.[N]
    array<string>    APP Code列表，当APP类型为APIC时，此参数为空。
  apps.[N].app_id
    string    APP编号。
  apps.[N].app_key
    string    APP的key。
  apps.[N].app_name
    string    APP名称。
  apps.[N].app_remark
    string    APP描述，默认为空。不超过200个字符。
  apps.[N].app_secret
    string    APP密钥。
  apps.[N].app_type
    string    APP类型。枚举值如下：
    - APIC：该APP注册在roma connect网关上
    - APIG：该APP注册在共享API网关上
    - DEDICATE_APIG：该APP注册在专享API网关上
  apps.[N].bounded_api_count
    integer    APP绑定API数量。
  apps.[N].created_at
    integer    APP创建时间。
  apps.[N].project_id
    string    项目ID。
  apps.[N].updated_at
    integer    APP更新时间。
  apps.[N].user_id
    string    APP创建用户ID。
  count
    integer    查询到的APP数量。
  total_count
    integer    APP总数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apps": [
    {
      "app_codes": [
        "53a7c6de82be4671b93414adf98c1c507d5cef29fbdd48d88a4dddb668b0f0ad",
        "3b5930537438461b9a3e81e5f21d56b49eadbe1047174574b9d2dde859beec54",
        "55804013463d4344ac37775ff8f6e9d8343933f8f0be420cb2e87bb5aad4c6a3"
      ],
      "app_id": "fb1a9eadd87b48abbd74b8ba1755dffd",
      "app_key": "b11ae87581b04b5284aa92b0d4ae332c",
      "app_name": "app_13e0",
      "app_remark": "ds",
      "app_secret": "cb5d1b57368b4f129b635332a03bf0e3",
      "app_type": "APIG",
      "bounded_api_count": 29,
      "created_at": 1683173880900,
      "project_id": "04f258c84780d5a52f3bc00dc15aa5e7",
      "updated_at": 1703160524345,
      "user_id": "04f258c8fb00d42a1f65c00df88cc4dc"
    }
  ],
  "count": 1,
  "total_count": 1
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
