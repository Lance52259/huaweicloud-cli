# DeleteNotification

该接口用于删除指定订阅管理

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/link/instances/{{instance_id}}/notifications/{{notification_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --notification_id
    required    integer    path    订阅管理ID
```

## 请求示例

```bash
hcloud ROMA DeleteNotification --cli-profile=profileName --project_id=value --instance_id=value --notification_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ROMA.00110006",
  "error_msg": "The resource does not exist. Check whether the resource ID 1 is correct.",
  "requestId": "624c8be1-39b6-47b7-941d-c159aced368a-1619602544650-cnnorth7a-P-romalink-service01"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
