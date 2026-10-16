# ShowLiveWarningInfo

该接口用查询直播建配置风险信息。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/smart-live-rooms/{{room_id}}/live-warning-info`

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
  --room_id
    required    string    path    直播间ID。
```

## 请求示例

1. 执行 `hcloud MetaStudio ShowLiveWarningInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowLiveWarningInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "room_id": "value"
  }
}
```

```bash
hcloud MetaStudio ShowLiveWarningInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  live_warning_info.[N].warning_type
    string    告警类型。
    - TOO_LESSS_SCRIPT_ITEMS：段落（话术）数量太少。
    - TOO_SHORT_SCRIPT_TIME：段落（话术）总时长太短。
    - TOO_LESS_DANMAKU_RULES： 弹幕互动规则太少。
    - RANDOM_PLAY_CLOSED: 随机播放开关关闭。
    - ROTATION_MODEL_CLOSED: 主播轮转未配置。
  limit_duration
    integer    **参数解释**：
    配置的最大直播时长。单位小时。
    0 为不限制。
    **约束限制**：
    停止直播逻辑配置为立即停止则直播停止误差在5分钟之内。其他逻辑则加上处理时长。
    **默认取值**：
    不设置则表示不限时。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "live_warning_info": [
    {
      "warning_type": "TOO_LESSS_SCRIPT_ITEMS"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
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
