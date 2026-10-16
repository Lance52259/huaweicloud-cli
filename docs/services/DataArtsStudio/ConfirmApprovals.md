# ConfirmApprovals

审批驳回/通过，单个或多个action-id=reject/resolve。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/design/approvals/action`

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
  --action-id
    required    string    query    处理审批单结果类型。
    枚举值：
      - reject: 审批驳回
      - resolve: 审批通过
  --ids.[N]
    required    array<string>    body    审批单ID列表，ID字符串。
  --msg
    required    string    body    审批单信息，审批人填写的审批意见。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ConfirmApprovals --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ConfirmApprovals --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ids": [
      {}
    ],
    "msg": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action-id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ConfirmApprovals --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.id
    string    批量审批ID，ID字符串。
  data.value.tenant_id
    string    项目ID。
  data.value.group_id
    string    组ID，ID字符串。
  data.value.biz_name
    string    业务名。
  data.value.biz_id
    string    业务ID，ID字符串。
  data.value.operation_status
    string    操作结果类型枚举。RUNNING(运行中)、SUCCESS(操作成功)、FAILED(操作失败)。
    枚举值：
      - RUNNING: 运行中
      - SUCCESS: 操作成功
      - FAILED: 操作失败
  data.value.operation_type
    string    类型。
  data.value.biz_info
    string    业务详情。
  data.value.create_by
    string    创建人。
  data.value.remark
    string    remark信息。
  data.value.total
    integer    总数。
  data.value.success
    integer    操作成功个数。
  data.value.failed
    integer    操作失败个数。
  data.value.rate
    string    当前进度。
  data.value.logs
    string    日志。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "biz_id": "string",
      "biz_info": "string",
      "biz_name": "string",
      "create_by": "string",
      "failed": 0,
      "group_id": "string",
      "groups": [
        null
      ],
      "id": "string",
      "logs": "string",
      "operation_status": "RUNNING",
      "operation_type": "string",
      "rate": "string",
      "remark": "string",
      "success": 0,
      "tenant_id": "string",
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
