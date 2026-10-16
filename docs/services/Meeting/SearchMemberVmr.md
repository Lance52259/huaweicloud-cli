# SearchMemberVmr

企业用户通过该接口查询个人已分配的云会议室及个人会议ID。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/member/vmr`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --limit
    optional    integer    query    查询数量。
    默认值：10。
  --offset
    optional    integer    query    查询偏移量,若超过最大数量，则返回最后一页的数据。
    默认值：0。
  --searchKey
    optional    string    query    搜索条件。支持云会议室名称、ID模糊搜索。
  --specialVmr
    optional    boolean    query    查询VMR的类型。不填则查询所有类型。
    * false:个人会议ID
    * true:云会议室
```

## 请求示例

1. 执行 `hcloud Meeting SearchMemberVmr --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchMemberVmr --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "searchKey": "value",
    "specialVmr": true
  }
}
```

```bash
hcloud Meeting SearchMemberVmr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    页面起始页，从0开始。
  limit
    integer    每页显示的条目数量。
    默认值：10。
  count
    integer    总数量。
  data.[N].id
    string    云会议室的ID。
    > 对应[[创建会议](https://support.huaweicloud.com/api-meeting/meeting_21_0014.html)](tag:hws)[[创建会议](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0014.html)](tag:hk)接口中的vmrID。
  data.[N].vmrId
    string    云会议室的固定会议ID或者个人会议ID。
    > 对应[[创建会议](https://support.huaweicloud.com/api-meeting/meeting_21_0014.html)](tag:hws)[[创建会议](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0014.html)](tag:hk)接口中的vmrConferenceID。
  data.[N].vmrName
    string    云会议室名称。
  data.[N].gustPwd
    string    来宾密码。
  data.[N].gustJoinUrl
    string    来宾与会链接。
  data.[N].chairPwd
    string    主持人密码。
  data.[N].chairJoinUrl
    string    主持人与会链接。
  data.[N].allowGustFirst
    boolean    允许来宾先入会。
  data.[N].gustFirstNotice
    boolean    云会议室被使用后是否通知会议室所有者。
  data.[N].vmrMode
    integer    VMR模式。
    * 0: 个人会议ID
    * 1: 云会议室
    * 2: 网络研讨会
  data.[N].vmrPkgId
    string    云会议室套餐包的id，仅云会议室返回。
  data.[N].vmrPkgName
    string    云会议室套餐包的名称，仅云会议室返回。
  data.[N].vmrPkgParties
    integer    云会议室套餐包的会议并发方数，仅云会议室返回。
  data.[N].status
    integer    云会议室状态。
    * 0：正常
    * 1：停用
    * 2：未分配
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": {
    "allowGustFirst": true,
    "chairJoinUrl": null,
    "chairPwd": null,
    "gustFirstNotice": true,
    "gustJoinUrl": null,
    "gustPwd": null,
    "id": "a27ea4d4b75d4769822fa0978cce99eb",
    "status": 0,
    "vmrId": 938305104,
    "vmrMode": 0,
    "vmrName": "云会议室5104",
    "vmrPkgId": "b27ea4d4b75d4769822fa0978cce99eb",
    "vmrPkgName": "大型云会议室-50方",
    "vmrPkgParties": 1
  },
  "limit": 5,
  "offset": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
