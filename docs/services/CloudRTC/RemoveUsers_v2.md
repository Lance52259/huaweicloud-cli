# RemoveUsers

调用此接口强制用户离开房间。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v2
- 请求方式：`POST /v2/apps/{{app_id}}/rooms/{{room_id}}/batch-remove-users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --app_id
    required    string    path    应用id
  --room_id
    required    string    path    房间id
  --user_ids.[N]
    required    array<string>    body    用户ID
```

## 请求示例

1. 执行 `hcloud CloudRTC RemoveUsers/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC RemoveUsers/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "user_ids": [
      {}
    ]
  },
  "path": {
    "app_id": "value",
    "room_id": "value"
  }
}
```

```bash
hcloud CloudRTC RemoveUsers/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "RTC.00002xxx",
  "error_msg": "InternalError"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
