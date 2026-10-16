# Execute2dModelTrainingCommandByUser

该接口用于租户执行分身数字人模型训练任务命令，如提交训练审核等。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-human-training-manage/user/jobs/{{job_id}}/command`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --job_id
    required    string    path    任务ID。
  --command
    required    string    body    命令类型。
    * SUBMITVERIFYING: 提交审核
    * CONFIRM_ACCEPT：用户确认训练效果
    * CONFIRM_REJECT：用户驳回训练效果
    * CONFIRM_ANSWER：用户答复
    * CONFIRM_PENDING：用户挂起任务
    * CONFIRM_ACTIVE：用户激活任务
    * GET_MULTIPART_UPLOADED：获取训练视频已上传分片信息
    * CONFIRM_REPAIR:用户发起优化模型请求
    * CONFIRM_MULTIPART_UPLOADED：确认训练视频所有分片文件已上传
    * GET_ACTION_VIDEO_MULTIPART_UPLOADED：获取动作编排视频分片上传地址
    * CONFIRM_ACTION_VIDEO_MULTIPART_UPLOADED：确认动作编排视频所有分片文件已上传
    * CONFIRM_AUTHORIZATION_LETTER：确认授权书已上传
    > * CONFIRM_ACCEPT、CONFIRM_REJECT、CONFIRM_ANSWER、CONFIRM_PENDING、CONFIRM_ACTIVE命令仅NA白名单用户可用。
    * DELETE_JOB_VIDEO：删除任务相关视频
  --command_message
    optional    string    body    命令类型：
    * UPDATE_VIDEO: 更新视频
    * UPLOAD_VIDEO: 上传视频
    * CONFIRM_ACTION_VIDEO: 确认动作编排视频
    * GET_ACTION_VIDEO_MULTIPART: 获取动作编排视频分片
  --comment_data.attachment_name.[N]
    optional    array<string>    body    附件名字
  --comment_data.comment_message
    optional    string    body    消息。
  --comment_data.comment_title
    optional    string    body    标题。
  --operation_reason
    optional    string    body    操作原因
```

## 请求示例

1. 执行 `hcloud MetaStudio Execute2dModelTrainingCommandByUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio Execute2dModelTrainingCommandByUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "command": "value",
    "command_message": "value",
    "comment_data": {
      "attachment_name": [
        {}
      ],
      "comment_message": "value",
      "comment_title": "value"
    },
    "operation_reason": "value"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio Execute2dModelTrainingCommandByUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  commond_result
    string    命令执行结果。
    * EXCUTE_SUCCESS: 命令提交成功
    * EXCUTE_FAILED: 命令提交失败
  attachment_upload_url.[N]
    array<string>    附件上传地址
  multipart_data.[N].part_number
    string    分片编号
  multipart_data.[N].etag
    string    分片文件标识
  excute_failed_msg
    string    命令执行失败原因描述
  error_info.error_code
    string    错误码。
  error_info.error_msg
    string    错误描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "commond_result": "EXCUTE_SUCCESS"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
