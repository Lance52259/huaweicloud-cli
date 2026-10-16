# SearchResourceOpRecord

SP根据根据条件查询企业的资源操作记录，支持根据resourceId模糊搜索。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/sp/corp/{{corp_id}}/resource-record`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --corp_id
    required    string    path    企业id。
  --endExpireDate
    optional    integer    query    查询过期时间在该时间戳之前的订单操作记录。
  --endOperateDate
    optional    integer    query    查询操作时间在该时间戳之前的订单操作记录。
  --limit
    optional    integer    query    查询数量。
    默认值：10。
  --offset
    optional    integer    query    查询偏移量,若超过最大数量，则返回最后一页的数据。
    默认值：0。
  --operateType
    optional    integer    query    操作类型。
    - 0：添加
    - 1：删除
    - 2：修改
    - 3：停用
    - 4：启用
  --searchKey
    optional    string    query    搜索条件。
  --startExpireDate
    optional    integer    query    查询过期时间在该时间戳之后的订单操作记录。
  --startOperateDate
    optional    integer    query    查询操作时间在该时间戳之后的订单操作记录。
  --type
    optional    string    query    订单资源类型。
  --typeId
    optional    string    query    当前仅当资源类型为vmr时生效。
```

## 请求示例

1. 执行 `hcloud Meeting SearchResourceOpRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchResourceOpRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "corp_id": "value"
  },
  "query": {
    "endExpireDate": 1,
    "endOperateDate": 1,
    "limit": 1,
    "offset": 1,
    "operateType": 1,
    "searchKey": "value",
    "startExpireDate": 1,
    "startOperateDate": 1,
    "type": "value",
    "typeId": "value"
  }
}
```

```bash
hcloud Meeting SearchResourceOpRecord --cli-profile=profileName --cli-jsonInput=request.json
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
      "editable": true,
      "expireDate": 2549030400000,
      "id": "b974dfbe2daf456880afd10c80d12c9f",
      "status": 0,
      "type": "VMR",
      "typeDesc": null,
      "typeId": "ff808081699b56cb0169c411a0980152"
    }
  ],
  "limit": 5,
  "offset": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
