# SearchCorpResources

企业管理员根据条件查询企业资源订单列表。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/corp/resource-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --endExpireDate
    optional    integer    query    查询过期时间在该时间戳之前的资源项。
  --limit
    optional    integer    query    查询数量。
    默认值：10。
  --offset
    optional    integer    query    查询偏移量,若超过最大数量，则返回最后一页的数据。
    默认值：0。
  --orderId
    optional    string    query    订单Id。
  --searchKey
    optional    string    query    搜索条件，支持resourceId模糊查询。
  --startExpireDate
    optional    integer    query    查询过期时间在该时间戳之后的资源项。
  --status
    optional    integer    query    订单状态。
    - 0：正常
    - 1：到期
    - 2：停用
  --type
    optional    string    query    资源类型。
    - VMR        - 云会议室
    - CONF_CALL  - 会议并发数
    - HARD_1080P - 1080P硬终端
    - HARD_720P  - 720P硬终端
    - SOFT       - 软终端用户数
    - ROOM       - 大屏软终端
    - LIVE       - 直播推流
    - RECORD     - 录播空间
    - HARD_THIRD_PARTY - 第三方硬终端帐号
    - HUAWEI_VISION -智慧屏
    > 查询网络研讨会资源时type字段为VMR。
  --typeId
    optional    string    query    资源类型Id,若想搜索5方VMR时，需携带5方vmrpkg对应的id。
  --vmrMode
    optional    integer    query    VMR模式，type为VMR时传递该参数
    * 0：个人会议ID
    * 1：云会议室
    * 2：网络研讨会
```

## 请求示例

1. 执行 `hcloud Meeting SearchCorpResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchCorpResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "endExpireDate": 1,
    "limit": 1,
    "offset": 1,
    "orderId": "value",
    "searchKey": "value",
    "startExpireDate": 1,
    "status": 1,
    "type": "value",
    "typeId": "value",
    "vmrMode": 1
  }
}
```

```bash
hcloud Meeting SearchCorpResources --cli-profile=profileName --cli-jsonInput=request.json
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
    string    唯一标识若携带则以携带为准，企业内保证唯一，否则后台自动生成UUID。
  data.[N].type
    string    资源类型。
    - VMR        - 云会议室
    - CONF_CALL  - 会议并发数
    - HARD_1080P - 1080P硬终端
    - HARD_720P  - 720P硬终端
    - SOFT       - 软终端用户数
    - ROOM       - 大屏软终端
    - LIVE       - 直播推流
    - RECORD     - 录播空间
    - HARD_THIRD_PARTY - 第三方硬终端帐号
    - HUAWEI_VISION -智慧屏
    - IDEA_HUB   - ideahub
  data.[N].typeId
    string    资源标识，比如资源类型为VMR，则该参数为vmrPkgId。
  data.[N].typeDesc
    string    资源标识对应的回显描述,比如资源类型为VMR，则该参数为vmrPkgName。
  data.[N].vmrMode
    integer    VMR模式。
    - 0：个人会议ID
    - 1：云会议室
    - 2：网络研讨会
  data.[N].count
    integer    资源数量。
  data.[N].expireDate
    integer    到期时间,utc时间戳。
  data.[N].orderId
    string    资源对应的订单id。
  data.[N].status
    integer    资源状态:
    - 0：正常
    - 1：到期
    - 2：停用
  data.[N].editable
    boolean    标识资源是否可以编辑或删除。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "count": 10,
      "createDate": 1621791436677,
      "editable": true,
      "expireDate": 1640966400000,
      "id": "1747cfe902c34631999975417bf6bc1a",
      "orderId": "95152407f7f147149e7f3e8e5e4a84bc",
      "status": 0,
      "type": "VMR",
      "typeDesc": "网络研讨会_1000观众",
      "typeId": 2001000,
      "uncommercialType": null,
      "vmrMode": 2
    }
  ],
  "limit": 10,
  "offset": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
