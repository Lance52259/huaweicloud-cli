# CreateApplication

创建一个应用。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/application/v3.0/applications`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --name
    required    string    body    应用名称（长度1-64）。
  --project_id
    required    string    body    应用资源空间ID。多个时支持用逗号隔开，默认最大50个。
  --attachment_id
    optional    string    body    应用附件ID（已废弃）。
  --attachment_name
    optional    string    body    应用附件名称（已废弃）。
  --attachment_size
    optional    string    body    应用附件大小（已废弃）。
  --description
    optional    string    body    应用描述（长度0-256）。
  --enterprise_id
    optional    string    body    配额单元ID。多个时支持用逗号隔开，默认最大50个（已废弃）。
  --owner_description.[N]
    optional    array<string>    body    应用责任人描述，数组长度最大1000（数组元素长度0-256）。应用责任人，应用责任人电话，应用责任人邮箱，应用责任人描述此四个参数为关联参数，需要同时出现。
  --owner_email
    optional    string    body    应用责任人邮箱（长度0-64，需满足邮箱格式）。
  --owner_name
    optional    string    body    应用责任人（长度1-64）。
  --owner_phone
    optional    string    body    应用责任人电话（长度0-32）。
  --portal.[N].description
    optional    string    body    描述信息。
  --portal.[N].name
    optional    string    body    名称。
  --supporter_description.[N]
    optional    array<string>    body    应用实施人描述，数组长度最大1000（数组元素长度0-256）。应用实施人，应用实施电话，应用实施邮箱，应用实施人描述此四个参数为关联参数，需要同时出现。
  --supporter_email
    optional    string    body    应用实施邮箱（长度0-64，需满足邮箱格式）。
  --supporter_name
    optional    string    body    应用实施人（长度1-64）。
  --supporter_phone
    optional    string    body    应用实施电话（长度0-32）。
  --type_id
    optional    string    body    应用类型ID（长度32）。
  --vdc_id
    optional    string    body    VDC的ID（长度32，803新增，选择多资源空间必填，803以前的版本默认选择单个资源空间所在的vdc）。
  --version
    optional    string    body    应用版本（长度0-64）。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateApplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateApplication --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "attachment_id": "value",
    "attachment_name": "value",
    "attachment_size": "value",
    "description": "value",
    "enterprise_id": "value",
    "name": "value",
    "owner_description": [
      {}
    ],
    "owner_email": "value",
    "owner_name": "value",
    "owner_phone": "value",
    "portal": [
      {
        "description": "value",
        "name": "value"
      }
    ],
    "project_id": "value",
    "supporter_description": [
      {}
    ],
    "supporter_email": "value",
    "supporter_name": "value",
    "supporter_phone": "value",
    "type_id": "value",
    "vdc_id": "value",
    "version": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CreateApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "81CA72186F4D381289AE53EAFEEACC9C"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
