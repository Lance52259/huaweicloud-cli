# ListSmartLiveRooms

该接口用于智能直播间列表。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/smart-live-rooms`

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
  --confirm_state
    optional    string    query    直播间确认状态。此状态仅用于特定用户需要人工确认场景。
    - unconfirm: 未确认
    - confirmed：已确认
    - reject： 拒绝
  --dh_id
    optional    string    query    按数字人形象ID查询。
  --end_time
    optional    string    query    结束时间。格式遵循：RFC 3339 如"2021-01-10T10:43:17Z"。
  --limit
    optional    integer    query    每页显示的条目数量。
  --live_state
    optional    string    query    当前直播间直播状态。
    WAITING，PROCESSING，SUCCESS，FAILED，CANCELED对应直播任务状态
    NULL 对应没有直播任务
    可多个状态查询，使用英文逗号分隔。
  --model_name
    optional    string    query    按形象名称模糊查询。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --room_name
    optional    string    query    按直播间名称模糊查询。
  --room_type
    optional    string    query    按直播间类型查询。直播间类型。
    * NORMAL：普通直播间，直播间一直存在，可以反复开播
    * TEMP：临时直播间，直播任务结束后自动清理直播间。
    * TEMPLATE：直播间模板。
  --start_time
    optional    string    query    最近直播任务起始时间。格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  --template_own_type
    optional    string    query    按照自己拥有的和别人分享以及公共的模板进行查询
    * OWNED 自己拥有且暂未共享的
    * SHARED_TO_OHTERS 分享给别人的
    * SHARED_FROM_OHTERS 别人分享给我的
    * PUBLIC 公共模板
```

## 请求示例

1. 执行 `hcloud MetaStudio ListSmartLiveRooms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListSmartLiveRooms --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "confirm_state": "value",
    "dh_id": "value",
    "end_time": "value",
    "limit": 1,
    "live_state": "value",
    "model_name": "value",
    "offset": 1,
    "room_name": "value",
    "room_type": "value",
    "start_time": "value",
    "template_own_type": "value"
  }
}
```

```bash
hcloud MetaStudio ListSmartLiveRooms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    直播间总数。
  smart_live_rooms.[N].room_id
    string    直播间ID
  smart_live_rooms.[N].project_id
    string    租户id
  smart_live_rooms.[N].room_name
    string    直播间名称
  smart_live_rooms.[N].room_type
    string    直播间类型。
    * NORMAL：普通直播间，直播间一直存在，可以反复开播
    * TEMP：临时直播间，直播任务结束后自动清理直播间。
    * TEMPLATE：直播间模板。
  smart_live_rooms.[N].room_state
    string    直播间配置状态。
    - ENABLE: 直播间正常可用。
    - DISABLE： 直播间不可用。不可用原因在error_info中说明。
    - BLOCKED：直播间被冻结。冻结原因在error_info中说明。
  smart_live_rooms.[N].view_mode
    string    横竖屏类型。默认值为：VERTICAL。
    * LANDSCAPE：横屏。
    * VERTICAL： 竖屏。
  smart_live_rooms.[N].error_info.error_code
    string    错误码。
  smart_live_rooms.[N].error_info.error_msg
    string    错误描述。
  smart_live_rooms.[N].shared_config.shared_type
    string    **参数解释**：
    共享类型。
    **约束限制**：
    该配置仅用于模板
    **取值范围**：
    * PRIVATE：私有，仅本租户可访问。
    * PUBLIC：公开，所有租户可访问。当前仅提供系统资产可公开访问。
    * SHARED：共享，指定租户可访问。拥有者指定租户可访问。
    
    **默认取值**：
    不涉及。
  smart_live_rooms.[N].shared_config.shared_state
    string    **参数解释**：
    共享状态。
    **约束限制**：
    该配置仅用于shared_type为SHARED的模板。
    **取值范围**：
    * PUBLISHED：发布。模板可用。
    * DRAFT：草稿。编辑态，仅拥有者可访问。
    * REVIEW：审核态。不可编辑，仅拥有者/审核人员可查看。
    
    **默认取值**：
    不涉及。
  smart_live_rooms.[N].shared_config.expire_time
    string    **参数解释**：
    共享过期时间。空表示永久不过期。
    **约束限制**：
    该配置仅用于shared_type为SHARED的模板。
    格式遵循：RFC 3339，示例“2021*01*10T08:43:17Z”。
    **取值范围**：
    字符长度0-20位
    **默认取值**：
    不涉及。
  smart_live_rooms.[N].shared_config.allowed_project_ids.[N]
    array<string>    **参数解释**：
    允许访问本资产的租户列表。
    **约束限制**：
    该配置仅用于shared_type为SHARED的模板。
    **取值范围**：
    最大支持100个租户，重复的记录会被忽略。
    租户ID填写project_id，字符长度1-64位。
    **默认取值**：
    不涉及。
  smart_live_rooms.[N].room_description
    string    直播间描述。
  smart_live_rooms.[N].cover_url
    string    直播间封面图URL
  smart_live_rooms.[N].thumbnail
    string    直播间封面图URL
  smart_live_rooms.[N].model_infos.[N].model_asset_id
    string    模型资产ID，可以从资产库中查询。
  smart_live_rooms.[N].model_infos.[N].asset_name
    string    资产名称
  smart_live_rooms.[N].model_infos.[N].backup_model_asset_ids.[N]
    array<string>    主播轮换时备选主播数字人资产ID（仅形象资产，不包含音色），可以从资产库中查询。
  smart_live_rooms.[N].create_time
    string    创建时间，格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  smart_live_rooms.[N].update_time
    string    更新时间，格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  smart_live_rooms.[N].last_job_start_time
    string    开始直播时间，格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  smart_live_rooms.[N].last_job_end_time
    string    结束直播时间，格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  smart_live_rooms.[N].last_job_status
    string    当前直播状态
    - WAITING：任务等待执行
    - PROCESSING：任务执行中
    - SUCCEED：任务处理成功
    - FAILED：任务处理时变
    - CANCELED：任务取消
    - BLOCKED：任务被冻结
  smart_live_rooms.[N].priv_data
    string    私有数据，用户填写，原样带回。
  smart_live_rooms.[N].confirm_state
    string    直播间确认状态。此状态仅用于特定用户需要人工确认场景。
    - UNCONFIRM: 未确认
    - CONFIRMED：已确认
    - REJECT： 拒绝
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "smart_live_rooms": [
    {
      "create_time": "2022-11-30T06:59:55Z",
      "room_description": "课件",
      "room_id": "26f06524-4f75-4b3a-a853-b649a21aaf66",
      "room_name": "大自然的传说",
      "update_time": "2022-12-05T12:30:37Z"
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
