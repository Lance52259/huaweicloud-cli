# SetCustomMultiPicture

该接口用于设置会中多画面。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/mmc/control/conferences/display/customMultiPicture`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Conference-Authorization
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --conferenceID
    required    string    query    会议ID。
  --manualSet
    required    integer    body    是否为手工设置多画面。
    * 0： 系统自动多画面
    * 1： 手工设置多画面
  --imageType
    optional    string    body    画面类型。手工设置多画面时有效。
    - Single: 单画面
    - Two: 二画面
    - Three: 三画面
    - Three-2: 三画面
    - Three-3: 三画面
    - Three-4: 三画面
    - Four: 四画面
    - Four-2: 四画面
    - Four-3: 四画面
    - Five: 五画面
    - Five-2: 五画面
    - Six: 六画面
    - Six-2: 六画面
    - Six-3: 六画面
    - Six-4: 六画面
    - Six-5: 六画面
    - Seven: 七画面
    - Seven-2: 七画面
    - Seven-3: 七画面
    - Seven-4: 七画面
    - Eight: 八画面
    - Eight-2: 八画面
    - Eight-3: 八画面
    - Eight-4: 八画面
    - Nine: 九画面
    - Ten: 十画面
    - Ten-2: 十画面
    - Ten-3: 十画面
    - Ten-4: 十画面
    - Ten-5: 十画面
    - Ten-6: 十画面
    - Thirteen: 十三画面
    - Thirteen-2: 十三画面
    - Thirteen-3: 十三画面
    - Thirteen-4: 十三画面
    - Thirteen-5: 十三画面
    - Sixteen: 十六画面
    - Seventeen: 十七画面
    - Twenty-Five: 二十五画面
  --multiPicSaveOnly
    optional    boolean    body    多画面是否仅保存。
    * true： 仅保存
    * false： 保存并应用
    > * ”仅保存“效果：仅保存当前画面布局，不进行广播等操作。
    > * ”保存并应用“效果：1、当会议状态为广播多画面、声控单画面、声控多画面、主持人观看多画面时，保存并应用后，改变画面布局，不改变状态。2、当会议状态为非广播多画面、声控单画面、声控多画面、主持人观看多画面时，如自动多画面、广播与会者、点名与会者时，保存并应用后，变为广播多画面。
    > * 当处于广播多画面、声控多画面、声控单画面状态下，无法设置主持人观看多画面。
  --picLayoutInfo.subPicLayoutInfoList.[N].id
    optional    integer    body    多画面信息。
  --picLayoutInfo.subPicLayoutInfoList.[N].left
    optional    integer    body    子画面从左到右的索引。
  --picLayoutInfo.subPicLayoutInfoList.[N].top
    optional    integer    body    子画面从上到下的索引。
  --picLayoutInfo.subPicLayoutInfoList.[N].xSize
    optional    integer    body    子画面横向尺寸。
  --picLayoutInfo.subPicLayoutInfoList.[N].ySize
    optional    integer    body    子画面横向尺寸。
  --picLayoutInfo.x
    optional    integer    body    横向小格子数。
  --picLayoutInfo.y
    optional    integer    body    纵向小格子数。
  --subscriberInPics.[N].index
    optional    integer    body    多画面中每个画面的编号。编号从1开始。默认值为“1”。
  --subscriberInPics.[N].isAssistStream
    optional    integer    body    是否为辅流。默认值为0。
    * 0： 不是辅流
    * 1： 是辅流
  --subscriberInPics.[N].subscriber.[N]
    optional    array<string>    body    每个画面中与会者号码，从[[查询会议实时信息](https://support.huaweicloud.com/api-meeting/meeting_21_0029.html)](tag:hws)[[查询会议实时信息](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0029.html)](tag:hk)接口返回participants中的phone中获取。
  --switchTime
    optional    integer    body    表示轮询间隔,取值范围：10-120，默认10。单位：秒。
    当同一个子画面中包含有多个与会者时，此参数有效。
    > 仅针对专业会议终端生效，对软终端不生效。
```

## 请求示例

1. 执行 `hcloud Meeting SetCustomMultiPicture --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SetCustomMultiPicture --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "imageType": "value",
    "manualSet": 1,
    "multiPicSaveOnly": true,
    "picLayoutInfo": {
      "subPicLayoutInfoList": [
        {
          "id": 1,
          "left": 1,
          "top": 1,
          "xSize": 1,
          "ySize": 1
        }
      ],
      "x": 1,
      "y": 1
    },
    "subscriberInPics": [
      {
        "index": 1,
        "isAssistStream": 1,
        "subscriber": [
          {}
        ]
      }
    ],
    "switchTime": 1
  },
  "query": {
    "conferenceID": "value"
  }
}
```

```bash
hcloud Meeting SetCustomMultiPicture --cli-profile=profileName --cli-jsonInput=request.json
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
