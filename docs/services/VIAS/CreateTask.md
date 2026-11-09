# CreateTask

该接口用于创建任务

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/services/{{service_name}}/tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_name
    required    string    path    服务API名称
  --input.type
    required    string    body    任务的输入类型，创建时必填，视频源类型为video_source 时 不支持切换为其他的type。创建时可选类型有
    obs（对象存储服务存储的文件  仅云上任务支持，支持输出到webhook），
    url（指定的文件地址或取流地址  仅云上任务支持，支持输出到webhook），
    edgecamera（绑定在IEF的边缘摄像头  仅边缘任务支持，支持输出到webhook）,
    restful（从自定义的流媒体服务器通过Restful接口获取取流地址  云上和边缘任务均支持，支持输出到webhook），
    vcn（VCN设备  仅边缘任务支持）,
    video_source（使用VIAS平台视频中心管理的视频源，云上和边缘任务均支持），
    建议使用video_source类型，其他类型为了兼容老业务，后续将废弃。
     枚举值：
     - video_source
     - obs (不建议使用，后续废弃)
     - url (不建议使用，后续废弃)
     - edgecamera (不建议使用，后续废弃)
     - restful (不建议使用，后续废弃)
     - vcn (不建议使用，后续废弃)
  --name
    required    string    body    任务名称，只能由中文、字母（a～z A～Z）、数字（0～9）、中划线（-）、下划线（_）组成，长度范围为[1，100]
  --service_version
    required    string    body    服务版本号，需要满足正则：^[a-z0-9\.]{3,32}$
  --config.common
    optional    object    body    任务运行时指定的具体的自定义配置项，由服务发布者定义。整体呈json格式，具体配置项参见相应算法服务的说明
  --description
    optional    string    body    任务的描述，选填。长度不超过500
  --input.data.[N].bucket
    optional    string    body    OBS桶名，当输入为obs类型时必填
  --input.data.[N].certificate_check
    optional    boolean    body    是否需要对https请求进行证书校验，当输入为edgerestful类型时必填。取值为true或者false。
  --input.data.[N].device_id
    optional    string    body    VCN设备ID，当输入为vcn类型时必填
  --input.data.[N].headers
    optional    object    body    获取视频流地址的restful请求携带的请求头，当输入为edgerestful类型时可选。整体呈json格式，以键值对的形式表示请求头和取值，最多允许10组。
  --input.data.[N].id
    optional    string    body    IEF挂载的边缘设备的ID，当输入为edgecamera类型时必填
  --input.data.[N].path
    optional    string    body    OBS的路径，当输入为obs类型时必填
  --input.data.[N].rtsp_path_in_response
    optional    string    body    restful请求返回的body中，视频流地址的路径，当输入为edgerestful类型时必填。长度不超过1024
  --input.data.[N].stream_name
    optional    string    body    视频流名称
  --input.data.[N].stream_type
    optional    integer    body    准备进行分析的码流，当输入为vcn类型时选填。取值范围为1~3，其中1代表主码流，2代表子码流1,3代表子码流2
  --input.data.[N].url
    optional    string    body    url输入源的地址或者获取视频流地址的restful请求地址，当输入为url类型或者edgerestful类型时必填。长度不超过1000
  --input.data.[N].video_source_id
    optional    string    body    视频源id,当输入类型为video_source时必填。
  --input.vcn.ip
    optional    string    body    VCN服务器的IP地址，仅输入类型为vcn时需填且必填
  --input.vcn.password
    optional    string    body    VCN服务器的与账号对应的密码，仅输入类型为vcn时需填且必填,需要满足正则表达式^.{1,1000}$。
  --input.vcn.port
    optional    integer    body    VCN服务器的端口号，仅输入类型为vcn时需填且必填
  --input.vcn.username
    optional    string    body    VCN服务器的账号名，仅输入类型为vcn时需填且必填,需要满足正则表达式^.{1,100}$。
  --is_saved_as_template
    optional    boolean    body    是否保存为模板
  --output.dis.data_category.[N]
    optional    array<string>    body    任务输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
    【例如创建边缘人脸任务API中，输出结果支持data_category参数，取值范围为[FacaImage,OriginImage],分别表示是否发送人脸图和原始图】
  --output.dis.stream_name
    optional    string    body    DIS流名称，选用dis类型输出时必填，校验规则：^[-A-Za-z0-9_]{1,64}$。
  --output.event_center
    optional    boolean    body    输出方式是否选择为事件中心,选择 true或者1表示是,默认为false
  --output.obs.bucket
    optional    string    body    OBS桶名，选用obs类型输出时必填，校验规则：(pattern:“^\[a-z0-9](?!.*[-.]\[-.].*)(\[a-z0-9-.]{1,61})\[a-z0-9]$”)
  --output.obs.data_category.[N]
    optional    array<string>    body    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据
  --output.obs.path
    optional    string    body    OBS的路径，选用obs类型输出时必填，校验规则：^(?![/.\s])(?!.*//.*)([^:*?"<>|\\]{0,1023})(?<![.\s])$
  --output.webhook.data_category.[N]
    optional    array<string>    body    任务输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据
  --output.webhook.headers
    optional    object    body    结果回调时需要携带的请求头，选用webhook类型输出时必填。整体呈json格式，以键值对的形式表示请求头和取值，至少1组，至多10组
  --output.webhook.url
    optional    string    body    结果回调地址，选用webhook类型输出时必填
  --resource_order_id
    optional    string    body    资源订单id，与关联算法挂钩。非商用白名单的算法 就不用填，商用算法就为必填项，需要满足正则表达式^[a-z0-9-_]{4,36}$。
  --schedule.days_of_month.[N]
    optional    array<integer>    body    任务会在一个月的哪几天执行，当且仅当计划任务类型为monthly时，该字段需填且必填。1~31分别指代一个月中的1日至31日，当前系统不支持该参数。
  --schedule.days_of_week.[N]
    optional    array<integer>    body    任务会在一周的哪几天执行，当且仅当计划任务类型为weekly时，该字段需填且必填。1~7分别指代星期一至星期日
  --schedule.periods.[N].[N].begin_at
    optional    string    body    单个时间段执行的起始时间，必填。其余计划任务类型时，格式为hh:mm:ss
  --schedule.periods.[N].[N].end_at
    optional    string    body    单个时间段执行的结束时间，必填，其余计划任务类型时，格式为hh:mm:ss
  --schedule.timezone
    optional    string    body    用户所处的时区，使用计划任务时必填。精确到分钟
  --schedule.type
    optional    string    body    计划任务的类型，使用计划任务时必填。可选类型weekly（每周执行）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VIAS CreateTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIAS CreateTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "config": {
      "common": {
        "stream_direct": "reverse"
      }
    },
    "description": "hello world!",
    "input": {
      "data": [
        {
          "bucket": "obs-iva",
          "certificate_check": false,
          "device_id": "46459876132169871364#xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
          "headers": {
            "Content-Type": "application/json"
          },
          "id": "xxxxxxx-xxxxxxx-xxxxxxx-xxxxx-xxxxxx",
          "path": "/input/test.mp4",
          "rtsp_path_in_response": "data/url",
          "stream_name": "stream-test",
          "stream_type": 1,
          "url": "https://livestream.com/live/stream-test",
          "video_source_id": "string"
        }
      ],
      "type": "obs",
      "vcn": {
        "ip": "10.10.10.10",
        "password": "xxxxxxxxxx",
        "port": 60,
        "username": "user_test"
      }
    },
    "is_saved_as_template": true,
    "name": "task-test",
    "output": {
      "dis": {
        "data_category": [
          {}
        ],
        "stream_name": "dis-test"
      },
      "event_center": true,
      "obs": {
        "bucket": "obs-iva",
        "data_category": [
          {}
        ],
        "path": "output/"
      },
      "webhook": {
        "data_category": [
          {}
        ],
        "headers": {
          "appId": "10000000",
          "appKey": "24bnaxxxxxxxxxxxxxxxj9sdf"
        },
        "url": "https://api.huawei.com/v1/tasks"
      }
    },
    "resource_order_id": "string",
    "schedule": {
      "days_of_month": [
        {}
      ],
      "days_of_week": [
        {}
      ],
      "periods": [
        {
          "begin_at": "08:00:00",
          "end_at": "12:00:00"
        }
      ],
      "timezone": "+08:00",
      "type": "weekly"
    },
    "service_version": "string"
  },
  "path": {
    "project_id": "value",
    "service_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VIAS CreateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].id
    string    任务创建成功生成的任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "id": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "advice": "Ensure that the entered parameter is valid.",
  "detail": "string",
  "error_code": "VIAS.00010001",
  "error_msg": "Invalid parameter: user_id.",
  "params": [
    "string"
  ],
  "reason": "Invalid parameter."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "advice": "Ensure that the entered parameter is valid.",
  "detail": "string",
  "error_code": "VIAS.00010001",
  "error_msg": "Invalid parameter: user_id.",
  "params": [
    "string"
  ],
  "reason": "Invalid parameter."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
