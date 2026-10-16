# SaveLayout

该接口用于保存多画面布局。保存的多画面布局，只能在当前会议使用，会议结束后，保存的多画面布局就会释放。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/mmc/control/conferences/layOut`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Conference-Authorization
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --conferenceID
    required    string    query    会议ID。
  --restPicLayout.imageType
    optional    string    body    画面类型。
  --restPicLayout.layOutName
    optional    string    body    多画面布局名称。
  --restPicLayout.picNum
    optional    integer    body    多画面画面数量。
  --restPicLayout.subscriberInPics.[N].id.[N]
    optional    array<string>    body    每个画面中的与会者SIP号码。SIP号码可以通过[[查询企业通讯](https://support.huaweicloud.com/api-meeting/meeting_21_0512.html)](tag:hws)[[查询企业通讯](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0512.html)](tag:hk)获取。
  --restPicLayout.subscriberInPics.[N].index
    optional    integer    body    多画面中每个画面的编号，编号从1开始。
  --restPicLayout.subscriberInPics.[N].share
    optional    integer    body    是否为辅流。
    * 0： 不是辅流
    * 1： 是辅流
  --restPicLayout.switchTime
    optional    integer    body    多画面轮询时间，单位秒。
  --restPicLayout.uuid
    optional    string    body    布局UUID。
```

## 请求示例

1. 执行 `hcloud Meeting SaveLayout --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SaveLayout --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "restPicLayout": {
      "imageType": "value",
      "layOutName": "value",
      "picNum": 1,
      "subscriberInPics": [
        {
          "id": [
            {}
          ],
          "index": 1,
          "share": 1
        }
      ],
      "switchTime": 1,
      "uuid": "value"
    }
  },
  "query": {
    "conferenceID": "value"
  }
}
```

```bash
hcloud Meeting SaveLayout --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
