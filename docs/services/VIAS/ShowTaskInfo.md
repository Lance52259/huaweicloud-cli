# ShowTaskInfo

用于获取视频智能分析任务详情

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    作业ID
```

## 请求示例

```bash
hcloud VIAS ShowTaskInfo --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    任务ID
  name
    string    任务的名称
  creator
    string    任务创建者的用户名
  project_id
    string    任务创建者的项目ID
  description
    string    任务的描述
  release_id
    string    任务对应服务的ID
  service_id
    string    任务对应服务的ID
  created_at
    string    任务创建的时间
  updated_at
    string    任务最近一次状态更新的时间
  state
    string    任务当前的状态，分别为PENDING（等待中），RECOVERING（恢复中），STARTING（启动中），UPGRADING（升级中），CREATE_FAILED（创建失败），START_FAILED（启动失败），RUNNING（运行中），STOPPING（停止中），STOPPED（已停止），ABNORMAL（异常），SUCCEEDED（运行成功），FAILED（运行失败），DELETING（删除中），FREEZING（冻结中），FROZEN（已冻结）
  status
    string    任务状态的详情信息，仅部分状态会有详情信息
  error.code
    string    错误码
  error.message
    string    错误描述
  schedule_status
    string    计划任务的状态，分别为ACTIVATED（激活），INACTIVATED（未激活）
  schedule.type
    string    计划任务的类型，使用计划任务时必填。可选类型weekly（每周执行）。
  schedule.timezone
    string    用户所处的时区，使用计划任务时必填。精确到分钟
  schedule.days_of_week.[N]
    array<integer>    任务会在一周的哪几天执行，当且仅当计划任务类型为weekly时，该字段需填且必填。1~7分别指代星期一至星期日
  schedule.days_of_month.[N]
    array<integer>    任务会在一个月的哪几天执行，当且仅当计划任务类型为monthly时，该字段需填且必填。1~31分别指代一个月中的1日至31日，当前系统不支持该参数。
  schedule.periods.[N].[N].begin_at
    string    单个时间段执行的起始时间，必填。其余计划任务类型时，格式为hh:mm:ss
  schedule.periods.[N].[N].end_at
    string    单个时间段执行的结束时间，必填，其余计划任务类型时，格式为hh:mm:ss
  input.type
    string    任务的输入类型，创建时必填，视频源类型为video_source 时 不支持切换为其他的type。创建时可选类型有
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
  input.data.[N].video_source_id
    string    视频源id,当输入类型为video_source时必填。
  input.data.[N].stream_name
    string    视频流名称
  input.data.[N].bucket
    string    OBS桶名，当输入为obs类型时必填
  input.data.[N].path
    string    OBS的路径，当输入为obs类型时必填
  input.data.[N].url
    string    url输入源的地址或者获取视频流地址的restful请求地址，当输入为url类型或者edgerestful类型时必填。长度不超过1000
  input.data.[N].headers
    object    获取视频流地址的restful请求携带的请求头，当输入为edgerestful类型时可选。整体呈json格式，以键值对的形式表示请求头和取值，最多允许10组。
  input.data.[N].rtsp_path_in_response
    string    restful请求返回的body中，视频流地址的路径，当输入为edgerestful类型时必填。长度不超过1024
  input.data.[N].device_id
    string    VCN设备ID，当输入为vcn类型时必填
  input.data.[N].stream_type
    integer    准备进行分析的码流，当输入为vcn类型时选填。取值范围为1~3，其中1代表主码流，2代表子码流1,3代表子码流2
  input.data.[N].id
    string    IEF挂载的边缘设备的ID，当输入为edgecamera类型时必填
  input.data.[N].certificate_check
    boolean    是否需要对https请求进行证书校验，当输入为edgerestful类型时必填。取值为true或者false。
  input.vcn.ip
    string    VCN服务器的IP地址，仅输入类型为vcn时需填且必填
  input.vcn.port
    integer    VCN服务器的端口号，仅输入类型为vcn时需填且必填
  input.vcn.username
    string    VCN服务器的账号名，仅输入类型为vcn时需填且必填,需要满足正则表达式^.{1,100}$。
  input.vcn.password
    string    VCN服务器的与账号对应的密码，仅输入类型为vcn时需填且必填,需要满足正则表达式^.{1,1000}$。
  output.obs.bucket
    string    OBS桶名，选用obs类型输出时必填，校验规则：(pattern:“^\[a-z0-9](?!.*[-.]\[-.].*)(\[a-z0-9-.]{1,61})\[a-z0-9]$”)
  output.obs.path
    string    OBS的路径，选用obs类型输出时必填，校验规则：^(?![/.\s])(?!.*//.*)([^:*?"<>|\\]{0,1023})(?<![.\s])$
  output.obs.data_category.[N]
    array<string>    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据
  output.dis.stream_name
    string    DIS流名称，选用dis类型输出时必填，校验规则：^[-A-Za-z0-9_]{1,64}$。
  output.dis.data_category.[N]
    array<string>    任务输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
    【例如创建边缘人脸任务API中，输出结果支持data_category参数，取值范围为[FacaImage,OriginImage],分别表示是否发送人脸图和原始图】
  output.webhook.url
    string    结果回调地址，选用webhook类型输出时必填
  output.webhook.headers
    object    结果回调时需要携带的请求头，选用webhook类型输出时必填。整体呈json格式，以键值对的形式表示请求头和取值，至少1组，至多10组
  output.webhook.data_category.[N]
    array<string>    任务输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据
  output.event_center
    boolean    输出类型是否关联事件中心
  config.common
    object    任务运行时指定的具体的自定义配置项，由服务发布者定义。整体呈json格式，具体配置项参见相应算法服务的说明
  video_source_name
    string    视频源名称
  title
    string    算法中文名称
  group_name
    string    分组名称，多个以逗号分隔
  company
    string    厂商
  task_config
    string    任务算法配置
  type
    string    cloud或edge
  resource_order_id
    string    资源订单id
  package_id
    string    算法包id
  device_id
    string    设备id
  access_address
    string    接入地址
  algorithm_publish_id
    string    算法id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config": {
    "common": {}
  },
  "created_at": "2023-06-06T06:59:33.024Z",
  "creator": "test",
  "event_type": 0,
  "id": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "input": {
    "data": [
      {
        "video_source_id": "xxxxxxx-xxxxxxx-xxxxxxx-xxxxx-xxxxxx"
      }
    ],
    "type": "video_source"
  },
  "name": "qqqq_task",
  "output": {
    "event_center": true
  },
  "package_id": "xxxxxxx-xxxxxxx-xxxxxxx-xxxxx-xxxxxx",
  "priority": "low",
  "project_id": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "release_id": "xxxxxxx-xxxxxxx-xxxxxxx-xxxxx-xxxxxx",
  "service_id": "xxxxxxx-xxxxxxx-xxxxxxx-xxxxx-xxxxxx",
  "state": "PENDING",
  "steal": 0,
  "task_config": "\u003c?xml version=\"1.0\" encoding=\"UTF-8\"?\u003e\u003calgorithm\u003e\u003cconfig\u003e\u003ccommon\u003e\u003cparam titleCn=\"platform\" name=\"platform\" required=\"false\" titleEn=\"platform\" type=\"Object\"\u003e\u003cparam titleCn=\"project_id\" name=\"project_id\" required=\"false\" titleEn=\"project_id\" type=\"String\"/\u003e\u003cparam titleCn=\"domain_name\" name=\"domain_name\" required=\"false\" titleEn=\"domain_name\" type=\"String\"/\u003e\u003cparam titleCn=\"agency_name\" name=\"agency_name\" required=\"false\" titleEn=\"agency_name\" type=\"String\"/\u003e\u003cparam titleCn=\"domain_id\" name=\"domain_id\" required=\"false\" titleEn=\"domain_id\" type=\"String\"/\u003e\u003cparam titleCn=\"task_id\" name=\"task_id\" required=\"false\" titleEn=\"task_id\" type=\"String\"/\u003e\u003c/param\u003e\u003c/common\u003e\u003c/config\u003e\u003c/algorithm\u003e",
  "type": "0",
  "updated_at": "2023-06-06T06:59:33.024Z",
  "video_source_name": "url_test"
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
