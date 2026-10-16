# LiveEventReport

该接口用于上报直播间事件。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/smart-live-rooms/{{room_id}}/smart-live-jobs/{{job_id}}/live-event-report`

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
  --x-mss-auth-key
    optional    string    header    鉴权Key。通过HmacSHA256生成的鉴权key
  --x-mss-expires-time
    optional    integer    header    **参数解释**：
    鉴权key过期时间。从1970年1月1日（UTC/GMT的午夜）开始所经过的毫秒数。
  --job_id
    required    string    path    任务ID。
  --room_id
    required    string    path    直播间ID。
  --auth_key
    optional    string    query    鉴权Key。通过HmacSHA256生成的鉴权key
  --expires_time
    optional    integer    query    鉴权key过期时间。从1970年1月1日（UTC/GMT的午夜）开始所经过的毫秒数。
  --refresh_url
    optional    boolean    query    是否刷新URL
  --total
    required    integer    body    **参数解释**：
    事件条目数。
  --events.[N].content
    optional    string    body    事件内容。
    事件类型不同，content内容也不同，定义如下所示：
    - type=1 弹幕信息
      content定义：
        * user:用户，json
        * content: string,弹幕内容  
      user定义：
        * userId：用户id，string
        * name：用户姓名，string
        * level：用户平台等级，int
        * badge：用户牌子名称，string
        * badgeLevel：牌子等级，int  
      举例：
      ```json
      {
        "timestamp": 1694481224245,
        "type": 1,
        "content": "{\"user\":{\"userId\":\"2027271526\",\"name\":\"***\",\"level\":17,\"badge\":\"\",\"badgeLevel\":0},\"content\":\"***\"}"
      }
      ```
    - type=2 用户入场
      content定义：
        * user:用户，json  
      举例：
      ```json
      {
        "timestamp": 1694481227655,
        "type": 2,
        "content": "{\"user\":{\"userId\":\"2978899271\",\"name\":\"***\",\"level\":1,\"badge\":\"\",\"badgeLevel\":0}}"
      }
      ```
    - type=3 用户点赞 
      content定义：
        * user：用户，json  
      举例：
      ```json
      {
        "timestamp": 1694481227655,
        "type": 2,
        "content": "{\"user\":{\"userId\":\"2978899271\",\"name\":\"***\",\"level\":1,\"badge\":\"\",\"badgeLevel\":0}}"
      }
      ```
    - type=4 用户送礼
      content定义：
        * user：用户，json
        * gift：礼物信息,json  
      gift定义：
        * giftName：礼物名称，string
        * giftNum：礼物数量，int
        * totalValue：此处礼物总价值，int
        * giftValue：单个礼物价值，int  
      举例：
      ```json
      {
        "timestamp": 1690531652862,
        "type": 4,
        "content": "{\"gift\":{\"giftName\":\"小星星\",\"giftNum\":10,\"totalValue\":10,\"giftValue\":3},\"user\":{\"userId\":\"douyin_95882940927\",\"name\":\"纯爱战士熙熙\",\"level\":2,\"badge\":\"\",\"badgeLevel\":0}}"
      }
      ```
    - type=5 用户订阅 
      暂未使用
    - type=6 房间观看人数
      content定义：
        * numberOfViewers：房间观看人数，int  
      举例：
      ```json
      {
        "timestamp": 1694481236886,
        "type": 6,
        "content": "{\"numberOfViewers\":5466}"
      }
      ```
  --events.[N].timestamp
    optional    integer    body    **参数解释**：
    事件戳。从1970-01-01 00:00:00:000开始的毫秒数
  --events.[N].type
    optional    integer    body    **参数解释**：
    事件类型。
    * 1 弹幕信息
    * 2 用户入场
    * 3 用户点赞
    * 4 用户送礼
    * 5 用户订阅\关注
    * 6 房间观看人数
  --review_config.no_need_review
    optional    boolean    body    免审核。 目前仅白名单用户可使用此参数，非白名单用户跟随系统策略审核。
```

## 请求示例

1. 执行 `hcloud MetaStudio LiveEventReport --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio LiveEventReport --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "events": [
      {
        "content": "value",
        "timestamp": 1,
        "type": 1
      }
    ],
    "review_config": {
      "no_need_review": true
    },
    "total": 1
  },
  "path": {
    "job_id": "value",
    "project_id": "value",
    "room_id": "value"
  },
  "query": {
    "auth_key": "value",
    "expires_time": 1,
    "refresh_url": true
  }
}
```

```bash
hcloud MetaStudio LiveEventReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  live_event_report_url
    string    刷新后的直播事件上传URL
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "live_event_report_url": "https://{endpoint}/v1/70b76xxxxxx34253880af501cdxxxxxx/smart-live-rooms/24bad716-87b1-45e5-8912-6102f7693265/smart-live-jobs/26f06524-4f75-4b3a-a853-b649a21aaf66/live-event-report"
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
