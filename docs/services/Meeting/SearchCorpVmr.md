# SearchCorpVmr

企业管理员通过该接口分页查询企业的云会议室。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/corp/vmr`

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
    optional    string    query    搜索条件。支持云会议室名称、ID及分配的用户、硬终端名称模糊搜索。
  --status
    optional    integer    query    云会议室状态。不填则查询所有。
    * 0：正常
    * 1：停用
    * 2：未分配
  --vmrMode
    optional    integer    query    VMR模式。不填则默认为云会议室。
    - 1：云会议室
    - 2：网络研讨会
```

## 请求示例

1. 执行 `hcloud Meeting SearchCorpVmr --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchCorpVmr --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "searchKey": "value",
    "status": 1,
    "vmrMode": 1
  }
}
```

```bash
hcloud Meeting SearchCorpVmr --cli-profile=profileName --cli-jsonInput=request.json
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
    string    云会议室的固定会议ID。
    > 对应[[创建会议](https://support.huaweicloud.com/api-meeting/meeting_21_0014.html)](tag:hws)[[创建会议](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0014.html)](tag:hk)接口中的vmrConferenceID。
  data.[N].vmrName
    string    云会议室名称。
  data.[N].vmrPkgName
    string    云会议室套餐名称。
  data.[N].vmrPkgParties
    integer    云会议室套餐会议并发方数。
  data.[N].maxAudienceParties
    integer    最大观众与会方数（仅网络研讨会有效）。
  data.[N].member.id
    string    唯一标识。
  data.[N].member.mark
    string    id对应的回显描述，一般为名称等。
  data.[N].device.id
    string    唯一标识。
  data.[N].device.mark
    string    id对应的回显描述，一般为名称等。
  data.[N].status
    integer    云会议室状态。
    * 0：正常
    * 1：冻结
    * 2：未分配
  data.[N].expireDate
    integer    到期时间的时间戳，单位毫秒。
  data.[N].commercialMaxAudienceParties
    integer    按次资源转商后，商用规格最大观众与会方数（仅网络研讨会有效）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "commercialMaxAudienceParties": 1000,
      "device": {
        "id": "e27ea4d4b75d4769822fa0978cce99eb",
        "mark": "938e581b45814d03bd9916753bccd4f9"
      },
      "expireDate": 1666195200000,
      "id": "5162fa32dc7e47afafeee39a72a2eec3",
      "maxAudienceParties": 1000,
      "status": 0,
      "vmrId": "912992631",
      "vmrName": "云会议室",
      "vmrPkgName": "小型云会议室-10方",
      "vmrPkgParties": 2
    }
  ],
  "limit": 5,
  "offset": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
