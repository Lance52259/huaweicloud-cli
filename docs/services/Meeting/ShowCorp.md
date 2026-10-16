# ShowCorp

获取企业。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/sp/corp/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --id
    required    string    path    企业id。
```

## 请求示例

```bash
hcloud Meeting ShowCorp --cli-profile=profileName --X-Access-Token=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  basicInfo.name
    string    企业名称。
  basicInfo.phone
    string    联系号码。
  basicInfo.country
    string    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  basicInfo.fax
    string    传真号码。
  basicInfo.email
    string    邮箱地址。
  basicInfo.address
    string    地址。
  basicInfo.description
    string    备注。
  basicInfo.spId
    string    企业所属SP ID。
  adminInfo.id
    string    用户UUID。
  adminInfo.account
    string    用户华为云会议帐号。
  adminInfo.name
    string    名称。
  adminInfo.adminType
    integer    管理员类型。
    - 0：默认管理员
    - 1：普通管理员
  adminInfo.email
    string    邮箱地址。
  adminInfo.phone
    string    联系电话。
  adminInfo.country
    string    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  resInfo.corpVcRes.vmrPkgList.[N].vmrPkgId
    string    云会议室套餐包id。
  resInfo.corpVcRes.vmrPkgList.[N].vmrName
    string    云会议室套餐包名称。
  resInfo.corpVcRes.vmrPkgList.[N].vmrPkgParties
    integer    云会议室套餐方数。
  resInfo.corpVcRes.vmrPkgList.[N].vmrPkgCount
    integer    该云会议室套餐分配的总数。
  resInfo.corpVcRes.vmrPkgList.[N].vmrPkgUsedCount
    integer    该套餐对应的云会议室已分配数量。
  resInfo.corpVcRes.te1080pHardCount
    integer    1080P硬终端接入帐号数量。
  resInfo.corpVcRes.te720pHardCount
    integer    720P硬终端接入帐号数量。
  resInfo.corpVcRes.teSoftCount
    integer    软终端账户数量。
  resInfo.corpVcRes.roomCount
    integer    电子白板（SmartRooms）接入帐号数量。
  resInfo.corpVcRes.recordCapability
    integer    录播存储空间 (单位:G)。
  resInfo.corpVcRes.confCallCount
    integer    会议并发方数量。
  resInfo.corpVcRes.liveCount
    integer    直播端口数量。
  resInfo.corpVcRes.thirdPartyHardCount
    integer    第三方硬终端接入帐号数量。
  resInfo.corpVcRes.hwVisionCount
    integer    智慧屏终端接入帐号数量。
  resInfo.corpVcRes.ideaHubCount
    integer    IdeaHub终端接入帐号数量。
  groupDTO.groupId
    string    分组Id。
  groupDTO.groupName
    string    分组名称。
  id
    string    企业id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "adminInfo": {
    "account": "zhangsan@corp",
    "adminType": 0,
    "country": "chinaPR",
    "email": "zhangsan@huawei.com",
    "id": "58eed901985149899b966242e0a7d644",
    "name": "zhangsan",
    "phone": "+86191****9092"
  },
  "basicInfo": {
    "address": "浙江杭州",
    "country": "chinaPR",
    "description": "description",
    "email": "zhangsan@huawei.com",
    "fax": "+123456789",
    "name": "华为技术有限公司",
    "phone": "+86191****9092",
    "spId": "8a8d1384700be6870170117caca923af"
  },
  "groupDTO": {
    "groupId": "297e87ec7713734b01771458c2d80000",
    "groupName": "test_group"
  },
  "resInfo": {
    "corpVcRes": {
      "confCallCount": 100,
      "hwVisionCount": 0,
      "ideaHubCount": 0,
      "liveCount": 0,
      "recordCapability": 0,
      "roomCount": 0,
      "te1080pHardCount": 100,
      "te720pHardCount": 100,
      "teSoftCount": 100,
      "thirdPartyHardCount": 100,
      "vmrPkgList": [
        {
          "vmrName": "大型云会议室-50方",
          "vmrPkgCount": 10,
          "vmrPkgId": "ff808081699b56cb0169c411a0980152",
          "vmrPkgParties": 50,
          "vmrPkgUsedCount": 0
        }
      ]
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
