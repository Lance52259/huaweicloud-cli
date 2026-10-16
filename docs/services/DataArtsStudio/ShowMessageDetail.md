# ShowMessageDetail

获取消息详情。此功能仅用作信息详情展示，不用做业务处理，因此不展示编号等后台参数。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service/messages/{{message_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --message_id
    required    string    path    消息信息id。
```

## 请求示例

```bash
hcloud DataArtsStudio ShowMessageDetail --cli-profile=profileName --project_id=value --workspace=value --message_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    申请编号
  api_apply_status
    string    申请状态
  api_apply_type
    string    申请类型
  api_id
    string    api编号
  api_name
    string    api名称
  api_using_time
    integer    使用截止时间
  app_id
    string    app编号
  app_name
    string    app名称
  apply_time
    integer    申请时间
  approval_time
    integer    授权时间
  approver_name
    string    审核人名称
  comment
    string    审核评论
  user_name
    string    申请人姓名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_apply_status": "STATUS_TYPE_PASSED",
  "api_apply_type": "APPLY_TYPE_APPLY",
  "api_id": null,
  "api_name": "api_demo",
  "api_using_time": 1580452617000,
  "app_id": null,
  "app_name": "app_demo",
  "apply_time": 1578875421000,
  "approval_time": null,
  "approver_name": null,
  "comment": "通过",
  "id": null,
  "user_name": "张三"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
