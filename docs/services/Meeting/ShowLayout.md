# ShowLayout

该接口用于查询当前会议已保存的多画面布局。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/control/conferences/layOut`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Conference-Authorization
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --conferenceID
    required    string    query    会议ID。
```

## 请求示例

```bash
hcloud Meeting ShowLayout --cli-profile=profileName --X-Conference-Authorization=value --conferenceID=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  returnCode
    integer    结果码。
    * 0：成功
    * 非0：失败
  returnDesc
    string    结果描述。
    * Success：成功
    * 其他：失败原因
  picLayouts.[N].switchTime
    integer    多画面轮询时间，单位秒。
  picLayouts.[N].picNum
    integer    多画面画面数量。
  picLayouts.[N].layOutName
    string    多画面布局名称。
  picLayouts.[N].imageType
    string    画面类型。
  picLayouts.[N].uuid
    string    布局UUID。
  picLayouts.[N].subscriberInPics.[N].index
    integer    多画面中每个画面的编号，编号从1开始。
  picLayouts.[N].subscriberInPics.[N].id.[N]
    array<string>    每个画面中的与会者SIP号码。SIP号码可以通过[[查询企业通讯](https://support.huaweicloud.com/api-meeting/meeting_21_0512.html)](tag:hws)[[查询企业通讯](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0512.html)](tag:hk)获取。
  picLayouts.[N].subscriberInPics.[N].share
    integer    是否为辅流。
    * 0： 不是辅流
    * 1： 是辅流
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "picLayouts": [
    {
      "imageType": "Two",
      "layOutName": "my_saved_layout",
      "subscriberInPics": [
        {
          "id": [
            "+99111221231895886#Desktop"
          ],
          "index": 1,
          "share": 0
        },
        {
          "id": [
            "+99111221231894887#Desktop"
          ],
          "index": 2,
          "share": 0
        }
      ],
      "switchTime": 10,
      "uuid": "aa3aaaf349f511edbea72fd2b9a0ad61"
    }
  ],
  "returnCode": 0,
  "returnDesc": "Success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
