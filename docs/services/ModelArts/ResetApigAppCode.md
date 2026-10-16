# ResetApigAppCode

重置指定API网关应用的指定的AppCode，只有APP的创建用户才可以重置AppCode，且只有共享/专享版APIG的APP才支持AppCode。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/app-auth/apps/{{app_id}}/app-code/{{app_code}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_code
    required    string    path    待重置的AppCode。
  --app_id
    required    string    path    APP编号，可通过APP列表接口获取。
  --app_name
    required    string    body    app名称。
  --app_remark
    optional    string    body    app备注。
  --workspace_id
    optional    string    body    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. 执行 `hcloud ModelArts ResetApigAppCode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ResetApigAppCode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_name": "value",
    "app_remark": "value",
    "workspace_id": "value"
  },
  "path": {
    "app_code": "value",
    "app_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts ResetApigAppCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app.app_codes.[N]
    array<string>    APP Code列表，当APP类型为APIC时，此参数为空。
  app.app_id
    string    APP编号。
  app.app_key
    string    APP的key。
  app.app_name
    string    APP名称。
  app.app_remark
    string    APP描述，默认为空。不超过200个字符。
  app.app_secret
    string    APP密钥。
  app.app_type
    string    APP类型。枚举值如下：
    - APIC：该APP注册在roma connect网关上
    - APIG：该APP注册在共享API网关上
    - DEDICATE_APIG：该APP注册在专享API网关上
  app.bounded_api_count
    integer    APP绑定API数量。
  app.created_at
    integer    APP创建时间。
  app.project_id
    string    项目ID。
  app.updated_at
    integer    APP更新时间。
  app.user_id
    string    APP创建用户ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app": {
    "app_codes": [
      "873810a2cd4e4a9c88df5979411d6a50753c0af4024840fcac59e37ce38364e4"
    ],
    "app_id": "f29eddd1443e4dceb76898f881c07a4d",
    "app_key": "bcb835430eab4c72bd45e2315d98fdb9",
    "app_name": "app_xq0XT",
    "app_remark": "autotest",
    "app_secret": "80dc4ab97b34456fbf73a04e83164a1b",
    "app_type": "APIG",
    "bounded_api_count": 0,
    "created_at": 1698745606957,
    "project_id": "04f258c84780d5a52f3bc00dc15aa5e7",
    "updated_at": 1703162907779,
    "user_id": "04f258c8fb00d42a1f65c00df88cc4dc"
  }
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
