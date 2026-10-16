# ExecuteApiToInstance

- 下线API。将已发布的API下线。下线后，所有授权关系都会被解除，API将无法再被调用。
- 停用API。将已发布的API临时下线。下线后，授权关系会保留，停用期间API将无法再被调用。
- 恢复API。将已停用的API恢复使用。恢复后， API重新提供调用。
> * 恢复请求的发起者若非审核人，需要API的审核人完成申请的审核。
> * 下线/停用请求的发起者，必须为API的审核人。
> * 下线/停用功能需要为已授权的应用预留充分的准备时间，需至少提前2天发起请求。若需要立即执行下线/停用，需要发起请求后，无有效的授权应用或是有效的授权应用均处理完消息（立即执行，或定期后完成执行）。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/service/apis/{{api_id}}/instances/{{instance_id}}/action`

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
  --api_id
    required    string    path    api编号。
  --instance_id
    required    string    path    集群编号。
  --action
    optional    string    body    操作类型
  --time
    optional    string    body    截止时间
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ExecuteApiToInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ExecuteApiToInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "time": "value"
  },
  "path": {
    "api_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ExecuteApiToInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
