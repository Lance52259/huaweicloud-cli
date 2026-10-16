# ShowSpResource

SP管理员查询SP的所有资源，包括已使用的资源。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/sp/resource`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --queryGroup
    optional    boolean    query    是否在查询资源信息时返回SP自主规划的媒体接入分组id，默认不查询。
```

## 请求示例

```bash
hcloud Meeting ShowSpResource --cli-profile=profileName --X-Access-Token=value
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
  corpCount.sumCount
    integer    总数。
  corpCount.trialCount
    integer    赠送数量。
  corpCount.expiredCount
    integer    到期数量。
  corpCount.expiringCount
    integer    即将到期数量，到期时间在30天内。
  corpCount.usedCount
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
  enablePstn
    boolean    在创建企业的时候设置的pstn权限开关。
  enableSMS
    boolean    企业是否通过短信形式发送会议通知。
  groupList.[N].groupId
    string    媒体接入分组id。
  groupList.[N].groupName
    string    分组名称。
  groupList.[N].groupType
    integer    分组类型。
  groupList.[N].remarks
    string    分组备注信息。
  groupList.[N].regionId
    string    区域ID，仅服务列表类型场景必填。
  groupList.[N].status
    integer    分组状态。
    - 0: 正常
    - 1: 停用，服务列表类型停用后创建企业就不会再自动分配到该分组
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
  "corpCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 1,
    "trialCount": 0,
    "usedCount": 0
  },
  "enablePstn": true,
  "enableSMS": true,
  "groupList": [
    {
      "groupId": "297e87ec7713734b01771458c2d80000",
      "groupName": "测试分组",
      "groupType": 3,
      "regionId": "393e8fec7413734b01s71458c2d80s01",
      "remarks": "测试",
      "status": 0
    }
  ],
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
