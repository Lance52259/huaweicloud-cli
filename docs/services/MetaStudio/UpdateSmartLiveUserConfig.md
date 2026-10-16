# UpdateSmartLiveUserConfig

该接口用于租户设置直播租户级配置。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/smart-live-configs/user-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --live_event_callback_config.auth_type
    optional    string    body    **参数解释**：
    认证类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * NONE：URL中自带认证。
    * MSS_A：HMACSHA256签名模式，在URL中追加参数hwSecret、hwTime。
      取值方式：hwSecret=hmac_sha256(Key, URI（live_event_callback_url）+ hwTime)&hwTime=hex(timestamp)
    * MSS_A_HEAD：HMACSHA256签名模式，参数hwSecret、hwTime放置在Head中。
      取值方式：x-hw-mss-secret=hmac_sha256(Key, URI（live_event_callback_url）+ hwTime)
        x-hw-mss-time=hex(timestamp)
    * MEITUAN_DEFAULT：仅用于美团平台调用回调使用。
  --live_event_callback_config.callback_event_type.[N]
    optional    array<string>    body    回调的直播事件类型
    * SHOOT_SCRIPT_SWITCH，剧本段落切换事件
    * RTMP_STREAM_STATE_CHANGE，RTMP链接发生变化回调事件
    * REPLY_COMMAND_FINISH，回复播放完成通知
  --live_event_callback_config.key
    optional    string    body    **参数解释**：
    密钥Key。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及。
  --live_event_callback_config.live_event_type_callback_url
    optional    string    body    **参数解释**：
    直播事件回调地址，为https地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-2048位。
    **默认取值**：
    不涉及。
  --live_exit_config.auto_stop_mode
    optional    string    body    **参数解释**：
    自动停止直播模式。
    * FORCE_EXIT：立即强制停止，不做其他逻辑处理。
    * SEGMENT_END:等待段落结束停止。
    * SCENE_END：等待场景结束停止。
    * SCRIPT_END：等待剧本结束停止。
    **约束限制**：
    不涉及
    **默认取值**：
    不设置则表示FORCE_EXIT。
  --live_exit_config.max_exception_waiting_duration
    optional    integer    body    **参数解释**：
    最大异常等待时长。单位分钟。 
    此数值配置为n，则标识检测到异常n分钟后触发立即停止直播逻辑。
    当前数值最大为60（1小时），特殊的，0表示不限时。
    **约束限制**：
    不涉及
    **默认取值**：
    不设置则为系统默认值，当前为3分钟，默认值可能会根据服务运行状态进行少许调整。
  --live_exit_config.max_live_duration
    optional    integer    body    **参数解释**：
    最大直播时长。单位小时。
    此数值配置为n，则标识起播后n小时后触发停止直播逻辑。
    当前数值最大为168（一周），特殊的，0表示不限时。
    **约束限制**：
    停止直播逻辑配置为立即停止则直播停止误差在5分钟之内。其他逻辑则加上处理时长。
    **默认取值**：
    不设置则表示不限时。
  --live_notify_config.action
    optional    string    body    确认操作。
    * add: 增加。
    * del: 删除。
    * replace：替换。
  --live_notify_config.notify_events.[N]
    optional    array<string>    body    * AUDIT_TEXT：直播在非人工退出场景（如最大时长中断，网络异常中断，欠费中断）中断。
```

## 请求示例

1. 执行 `hcloud MetaStudio UpdateSmartLiveUserConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio UpdateSmartLiveUserConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "live_event_callback_config": {
      "auth_type": "value",
      "callback_event_type": [
        {}
      ],
      "key": "value",
      "live_event_type_callback_url": "value"
    },
    "live_exit_config": {
      "auto_stop_mode": "value",
      "max_exception_waiting_duration": 1,
      "max_live_duration": 1
    },
    "live_notify_config": {
      "action": "value",
      "notify_events": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio UpdateSmartLiveUserConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
