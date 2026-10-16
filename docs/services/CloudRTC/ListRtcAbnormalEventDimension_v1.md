# ListRtcAbnormalEventDimension

查询指定APP下指定时间内的通话异常明细数据分布情况。

最大查询跨度1天。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v1
- 请求方式：`GET /v1/rtc/data/abnormal-event/dimension`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app
    required    string    query    应用ID
  --dimension
    optional    string    query    分组类型，支持同时指定两种类型
    - abnormal_type：异常类型
    - abnormal_factor：异常因素
  --end_time
    optional    string    query    查询结束时间。UTC时间，格式：YYYY-MM-DDThh:mm:ssZ，如2020-04-23T07:00:00Z，不填写则默认为当前时间。
  --room_id
    optional    string    query    房间ID
  --start_time
    optional    string    query    查询起始时间。UTC时间，格式：YYYY-MM-DDThh:mm:ssZ，如2020-04-23T06:00:00Z，不填写则默认读取过去1小时数据数据。
```

## 请求示例

1. 执行 `hcloud CloudRTC ListRtcAbnormalEventDimension/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC ListRtcAbnormalEventDimension/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "app": "value",
    "dimension": "value",
    "end_time": "value",
    "room_id": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud CloudRTC ListRtcAbnormalEventDimension/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dimensions.[N].abnormal_type
    integer    异常类型：
    - 1：进房慢(5s加入房间失败)
    - 2：视频卡顿
    - 3：音频卡顿
  dimensions.[N].abnormal_type_desc
    string    异常类型描述与异常类型对应，支持国际化，取值范围为：
    - 进房慢(5s加入房间失败)
    - 视频卡顿
    - 音频卡顿
  dimensions.[N].abnormal_factor
    integer    异常因素
    当异常类型为1时，异常因素取值范围为：
    - 1：建链失败
    - 2：房间非空闲
    - 3：服务器异常
    - 4：服务器反馈503
    - 5：鉴权失败
    - 6：鉴权重试
    - 7：时钟同步失败
    - 8：url错误
    - 9：终端内部异常
    - 90000004：SDK发出的加入房间信令响应超时
    - 90100009：web侧没有收到MSP下发的配置信息
    - 90100008：websocket链路建链失败
    - 10000001：服务侧返回的异常信息
    - 31000003：服务侧返回的异常信息
    - 32000030：服务侧返回的异常信息
    - 15：浏览器设置sdp异常
    当异常类型为2或者3时，异常因素取值范围为：
    - 1：系统CPU占用高
    - 2：App CPU占用高
    - 3：音频上行网络延时
    - 4：音频上行网络抖动
    - 5：视频上行网络延时
    - 6：视频上行网络抖动
    - 7：音频下行网络延时
    - 8：音频下行网络抖动
    - 9：视频下行网络延时
    - 10：视频下行网络抖动
    - 11：上行音频丢包
    - 12：上行视频丢包
    - 13：下行音频丢包
    - 14：下行视频丢包
    - 15：下行音频无声音
    - 16：其他
    - 17：对端用户离线
    - 18：对端用户无码流
    - 19：对端用户无帧率
    - 20：本端服务器下行无码流
    - 21：本端服务器下行无帧率
  dimensions.[N].abnormal_factor_desc
    string    异常因素描述，支持国际化
    当异常类型为1时，异常因素描述与异常因素对应，取值范围为：
    - 建链失败
    - 房间非空闲
    - 服务器异常
    - 服务器反馈503
    - 鉴权失败
    - 鉴权重试
    - 时钟同步失败
    - url错误
    - 终端内部异常
    - SDK发出的加入房间信令响应超时
    - web侧没有收到MSP下发的配置信息
    - websocket链路建链失败
    - 服务侧返回的异常信息
    - 服务侧返回的异常信息
    - 服务侧返回的异常信息
    - 浏览器设置sdp异常
    当异常类型为2或者3时，异常因素描述与异常因素对应，取值范围为：
    - 系统CPU占用高
    - App CPU占用高
    - 音频上行网络延时
    - 音频上行网络抖动
    - 视频上行网络延时
    - 视频上行网络抖动
    - 音频下行网络延时
    - 音频下行网络抖动
    - 视频下行网络延时
    - 视频下行网络抖动
    - 上行音频丢包
    - 上行视频丢包
    - 下行音频丢包
    - 下行视频丢包
    - 下行音频无声音
    - 其他
    - 对端用户离线
    - 对端用户无码流
    - 对端用户无帧率
    - 本端服务器下行无码流
    - 本端服务器下行无帧率
    其他情况，异常因素描述为：其他
  dimensions.[N].user_count
    integer    异常影响的用户数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dimensions": [
    {
      "abnormal_factor": 14,
      "abnormal_factor_desc": "下行视频丢包",
      "abnormal_type": 2,
      "abnormal_type_desc": "视频卡顿",
      "user_count": 1
    },
    {
      "abnormal_factor": 13,
      "abnormal_factor_desc": "下行音频丢包",
      "abnormal_type": 3,
      "abnormal_type_desc": "音频卡顿",
      "user_count": 1
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DATA.100011001",
  "error_msg": "Required String parameter 'app' is not present"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
