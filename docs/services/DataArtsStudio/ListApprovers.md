# ListApprovers

查询审批人列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/approvals/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --approver_name
    optional    string    query    审核人姓名。
  --limit
    optional    integer    query    每页查询条数，即查询Y条数据。默认值50，取值范围[1,100]。
  --offset
    optional    integer    query    查询起始坐标，即跳过X条数据，仅支持0或limit的整数倍，不满足则向下取整，默认值0。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListApprovers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListApprovers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "approver_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio ListApprovers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.total
    integer    总量。
  data.value.records.[N].id
    string    审批单ID，ID字符串。
  data.value.records.[N].approver_name
    string    审批人姓名。
  data.value.records.[N].user_id
    string    审批人ID。
  data.value.records.[N].user_name
    string    审批人名称。
  data.value.records.[N].email
    string    email信息。
  data.value.records.[N].user_type
    string    用户类型。
    枚举值：
      - BIZ_METRIC_OWNER: 业务指标责任人
      - APPROVER: 审批人
      - BIZ_METRIC_OWNER_AND_APPROVER: 业务指标责任人是审核人
  data.value.records.[N].phone_number
    string    电话号码。
  data.value.records.[N].create_by
    string    创建人。
  data.value.records.[N].create_time
    string    创建时间，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].app_name
    string    业务系统名称。
  data.value.records.[N].topic_urn
    string    smn主题urn。
  data.value.records.[N].project_id
    string    项目ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "records": [
        {
          "app_name": "string",
          "approver_name": "string",
          "create_by": "string",
          "create_time": "string",
          "email": "string",
          "id": "string",
          "phone_number": "string",
          "project_id": "string",
          "topic_urn": "string",
          "user_id": "string",
          "user_name": "string",
          "user_type": "BIZ_METRIC_OWNER"
        }
      ],
      "total": 0
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
