# ShowCorpResource

企业管理员通过该接口查询企业内资源及业务权限，包括查询已使用的资源情况。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/corp/resource`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
```

## 请求示例

```bash
hcloud Meeting ShowCorpResource --cli-profile=profileName --X-Access-Token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  te1080pHardCount.sumCount
    integer    总数。
  te1080pHardCount.trialCount
    integer    赠送数量。
  te1080pHardCount.expiredCount
    integer    到期数量。
  te1080pHardCount.expiringCount
    integer    即将到期数量，到期时间在30天内。
  te1080pHardCount.usedCount
    integer    已使用数（录播存储空间、会议并发、推流并发方数暂无法查询）。
  te720pHardCount.sumCount
    integer    总数。
  te720pHardCount.trialCount
    integer    赠送数量。
  te720pHardCount.expiredCount
    integer    到期数量。
  te720pHardCount.expiringCount
    integer    即将到期数量，到期时间在30天内。
  te720pHardCount.usedCount
    integer    已使用数（录播存储空间、会议并发、推流并发方数暂无法查询）。
  teSoftCount.sumCount
    integer    总数。
  teSoftCount.trialCount
    integer    赠送数量。
  teSoftCount.expiredCount
    integer    到期数量。
  teSoftCount.expiringCount
    integer    即将到期数量，到期时间在30天内。
  teSoftCount.usedCount
    integer    已使用数（录播存储空间、会议并发、推流并发方数暂无法查询）。
  roomCount.sumCount
    integer    总数。
  roomCount.trialCount
    integer    赠送数量。
  roomCount.expiredCount
    integer    到期数量。
  roomCount.expiringCount
    integer    即将到期数量，到期时间在30天内。
  roomCount.usedCount
    integer    已使用数（录播存储空间、会议并发、推流并发方数暂无法查询）。
  recordCapability.sumCount
    integer    总数。
  recordCapability.trialCount
    integer    赠送数量。
  recordCapability.expiredCount
    integer    到期数量。
  recordCapability.expiringCount
    integer    即将到期数量，到期时间在30天内。
  recordCapability.usedCount
    integer    已使用数（录播存储空间、会议并发、推流并发方数暂无法查询）。
  confCallCount.sumCount
    integer    总数。
  confCallCount.trialCount
    integer    赠送数量。
  confCallCount.expiredCount
    integer    到期数量。
  confCallCount.expiringCount
    integer    即将到期数量，到期时间在30天内。
  confCallCount.usedCount
    integer    已使用数（录播存储空间、会议并发、推流并发方数暂无法查询）。
  liveCount.sumCount
    integer    总数。
  liveCount.trialCount
    integer    赠送数量。
  liveCount.expiredCount
    integer    到期数量。
  liveCount.expiringCount
    integer    即将到期数量，到期时间在30天内。
  liveCount.usedCount
    integer    已使用数（录播存储空间、会议并发、推流并发方数暂无法查询）。
  thirdPartyHardCount.sumCount
    integer    总数。
  thirdPartyHardCount.trialCount
    integer    赠送数量。
  thirdPartyHardCount.expiredCount
    integer    到期数量。
  thirdPartyHardCount.expiringCount
    integer    即将到期数量，到期时间在30天内。
  thirdPartyHardCount.usedCount
    integer    已使用数（录播存储空间、会议并发、推流并发方数暂无法查询）。
  hwVisionCount.sumCount
    integer    总数。
  hwVisionCount.trialCount
    integer    赠送数量。
  hwVisionCount.expiredCount
    integer    到期数量。
  hwVisionCount.expiringCount
    integer    即将到期数量，到期时间在30天内。
  hwVisionCount.usedCount
    integer    已使用数（录播存储空间、会议并发、推流并发方数暂无法查询）。
  ideaHubCount.sumCount
    integer    总数。
  ideaHubCount.trialCount
    integer    赠送数量。
  ideaHubCount.expiredCount
    integer    到期数量。
  ideaHubCount.expiringCount
    integer    即将到期数量，到期时间在30天内。
  ideaHubCount.usedCount
    integer    已使用数（录播存储空间、会议并发、推流并发方数暂无法查询）。
  vmr.[N].vmrPkgId
    string    云会议室套餐包id。
  vmr.[N].vmrName
    string    云会议室套餐包名称。
  vmr.[N].vmrPkgParties
    integer    云会议室套餐方数。
  vmr.[N].vmrPkgCount
    integer    该云会议室套餐分配的总数。
  vmr.[N].vmrPkgUsedCount
    integer    该套餐对应的云会议室已分配数量。
  enablePstn
    boolean    在创建企业的时候设置的pstn权限开关。
  enableSMS
    boolean    企业是否通过短信形式发送会议通知。
  enableHybridCloud
    boolean    企业是否开启混合云模式。
  enableCloudDisk
    boolean    是否开启云盘。
  enableUc
    boolean    是否开启UC功能。
  enableAiMinutes
    boolean    是否开启Ai会议纪要。
  singleConfCallCount
    integer    单会议并发呼叫数。
  confLength
    integer    会议时长。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "confCallCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 6
  },
  "confLength": 0,
  "enableAiMinutes": false,
  "enableCloudDisk": true,
  "enableHybridCloud": true,
  "enablePstn": true,
  "enableSMS": true,
  "enableUc": true,
  "hwVisionCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 2,
    "trialCount": 0,
    "usedCount": 0
  },
  "ideaHubCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 0,
    "trialCount": 0,
    "usedCount": 0
  },
  "liveCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 6
  },
  "recordCapability": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 5
  },
  "roomCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 4
  },
  "singleConfCallCount": 0,
  "te1080pHardCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 1
  },
  "te720pHardCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 2
  },
  "teSoftCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 3
  },
  "thirdPartyHardCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 7
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "USG.000000003",
  "error_msg": "请检查参数是否合法",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "USG.000000004",
  "error_msg": "Illegal request",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
