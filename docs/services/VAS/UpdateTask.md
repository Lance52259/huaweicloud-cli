# UpdateTask

该接口用于更新服务作业

- 云服务：VAS（VAS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/services/{{service_name}}/tasks/{{task_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_name
    required    string    path    服务名称
  --task_id
    required    string    path    指定的服务作业ID
  --description
    optional    string    body    作业的描述，选填。长度不超过500。
  --input.data.[N].bucket
    optional    string    body    OBS桶名，当输入为obs类型时必填。
  --input.data.[N].certificate_check
    optional    boolean    body    是否需要对https请求进行证书校验，当输入为edgerestful类型时必填。取值为true或者false。
  --input.data.[N].device_id
    optional    string    body    VCN设备ID，当输入为vcn类型时必填。
  --input.data.[N].headers
    optional    object    body    获取视频流地址的restful请求携带的请求头，当输入为edgerestful类型时可选。整体呈json格式，以键值对的形式表示请求头和取值，最多允许10组。
  --input.data.[N].id
    optional    string    body    IEF挂载的边缘设备的ID，当输入为edgecamera类型时必填。
  --input.data.[N].node_id
    optional    string    body    IEF节点的ID，仅部分服务在输入类型为edgerestful或vcn时需填且必填。
  --input.data.[N].path
    optional    string    body    OBS的路径，当输入为obs类型时必填。
  --input.data.[N].rtsp_path_in_response
    optional    string    body    restful请求返回的body中，视频流地址的路径，当输入为edgerestful类型时必填。长度不超过1024。
  --input.data.[N].stream_name
    optional    string    body    VIS的视频流名称，当输入为vis类型时必填。
  --input.data.[N].stream_type
    optional    integer    body    准备进行分析的码流，当输入为vcn类型时选填。取值范围为1~3，其中1代表主码流，2代表子码流1,3代表子码流2。
  --input.data.[N].url
    optional    string    body    url输入源的地址或者获取视频流地址的restful请求地址，当输入为url类型或者edgerestful类型时必填。长度不超过1000。
  --input.type
    optional    string    body    作业的输入类型，必填。可选类型有obs（对象存储服务存储的文件），vis（视频接入服务的视频流），url（指定的文件地址或取流地址），edgecamera（绑定在IEF的边缘摄像头），edgerestful（从自定义的流媒体服务器通过Restful接口获取取流地址），vcn（VCN设备）。
  --input.vcn.ip
    optional    string    body    VCN服务器的IP地址，仅输入类型为vcn时需填且必填。
  --input.vcn.password
    optional    string    body    VCN服务器的与账号对应的密码，仅输入类型为vcn时需填且必填。
  --input.vcn.port
    optional    integer    body    VCN服务器的端口号，仅输入类型为vcn时需填且必填。
  --input.vcn.username
    optional    string    body    VCN服务器的账号名，仅输入类型为vcn时需填且必填。
  --name
    optional    string    body    作业的名称，必填。仅能包含汉字、字母、数字、中划线和下划线，长度介于1~100之间。
  --output.dis.data_category.[N]
    optional    array<string>    body    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
  --output.dis.stream_name
    optional    string    body    DIS流名称，选用dis类型输出时必填。
  --output.hosting.data_category.[N]
    optional    array<string>    body    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
  --output.localpath.data_category.[N]
    optional    array<string>    body    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
  --output.localpath.mount_source_path
    optional    string    body    挂载的源路径，存放作业运行结果的路径，选用localpath类型输出时必填。必须为linux路径，且为选用的边缘运行池挂载路径的子路径，长度不超过255。
  --output.obs.bucket
    optional    string    body    OBS桶名，选用obs类型输出时必填。
  --output.obs.data_category.[N]
    optional    array<string>    body    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
  --output.obs.path
    optional    string    body    OBS的路径，选用obs类型输出时必填。
  --output.webhook.data_category.[N]
    optional    array<string>    body    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
  --output.webhook.headers
    optional    object    body    结果回调时需要携带的请求头，选用webhook类型输出时必填。整体呈json格式，以键值对的形式表示请求头和取值，至少1组，至多10组。
  --output.webhook.url
    optional    string    body    结果回调地址，选用webhook类型输出时必填。
  --service_config.common
    optional    object    body    作业运行时指定的具体的算法配置项，部分服务需填且必填。整体呈json格式，具体配置项参见相应算法服务的说明。
  --timing.date
    optional    string    body    作业的执行日。当且仅当计划任务类型为once且为频率模式时，该字段需填且必填。格式形如yyyy-MM-dd。
  --timing.days_of_month.[N]
    optional    array<integer>    body    作业会在一个月的哪几天执行，当且仅当计划任务类型为monthly时，该字段需填且必填。1~31分别指代一个月中的1日至31日。
  --timing.days_of_week.[N]
    optional    array<integer>    body    作业会在一周的哪几天执行，当且仅当计划任务类型为weekly时，该字段需填且必填。1~7分别指代星期一至星期日。
  --timing.frequency.begin_at
    optional    string    body    单日内执行的起始时间，选填。格式形如hh:mm:ss。
  --timing.frequency.duration
    optional    integer    body    单次执行的运行时长，频率模式必填。取值范围在5~720之间，单位：分钟。
  --timing.frequency.end_at
    optional    string    body    单日内执行的结束时间，选填。格式形如hh:mm:ss。
  --timing.frequency.interval
    optional    integer    body    相邻两次执行之间的间隔，频率模式必填。取值范围在5~720之间，单位：分钟。
  --timing.periods.[N].begin_at
    optional    string    body    单个时间段执行的起始时间，和end_at需成对出现。计划任务类型为once时，格式为yyyy-MM-ddThh:mm:ss，其余计划任务类型时，格式为hh:mm:ss。
  --timing.periods.[N].end_at
    optional    string    body    单个时间段执行的结束时间，和begin_at需成对出现。计划任务类型为once时，格式为yyyy-MM-ddThh:mm:ss，其余计划任务类型时，格式为hh:mm:ss。
  --timing.timezone
    optional    string    body    用户所处的时区，使用计划任务时必填。精确到分钟。
  --timing.type
    optional    string    body    计划任务的类型，使用计划任务时必填。可选类型分别为once（仅执行一次），daily（每日执行），weekly（每周执行），monthly（每月执行）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VAS UpdateTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VAS UpdateTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "hello world!",
    "input": {
      "data": [
        {
          "bucket": "obs-iva",
          "certificate_check": false,
          "device_id": "46459876132169871364#abb6541c6d546c65ffee16ebaf5ce9ca",
          "headers": {
            "Content-Type": "application/json"
          },
          "id": "dd8xxxxx-xxxx-xxxx-xxxx-xxxxxx2f5bcb",
          "node_id": "841xxxxx-xxxx-xxxx-xxxx-xxxxxxf714fb",
          "path": "/input/test.mp4",
          "rtsp_path_in_response": "data/url",
          "stream_name": "stream-test",
          "stream_type": 1,
          "url": "https://livestream.com/live/stream-test"
        }
      ],
      "type": "obs",
      "vcn": {
        "ip": "10.10.10.10",
        "password": "password@test",
        "port": 60,
        "username": "user_test"
      }
    },
    "name": "task-test",
    "output": {
      "dis": {
        "data_category": [
          {}
        ],
        "stream_name": "dis-test"
      },
      "hosting": {
        "data_category": [
          {}
        ]
      },
      "localpath": {
        "data_category": [
          {}
        ],
        "mount_source_path": "/usr/local/"
      },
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
    "service_config": {
      "common": {
        "stream_direct": "reverse"
      }
    },
    "timing": {
      "date": "2020-01-01",
      "days_of_month": [
        {}
      ],
      "days_of_week": [
        {}
      ],
      "frequency": {
        "begin_at": "08:00:00",
        "duration": 5,
        "end_at": "20:00:00",
        "interval": 5
      },
      "periods": [
        {
          "begin_at": "08:00:00",
          "end_at": "12:00:00"
        }
      ],
      "timezone": "+08:00",
      "type": "daily"
    }
  },
  "path": {
    "project_id": "value",
    "service_name": "value",
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VAS UpdateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    作业ID
  name
    string    作业的名称
  creator
    string    作业创建者的用户名
  project_id
    string    作业创建者的项目ID
  description
    string    作业的描述
  service_name
    string    作业对应服务的名称
  service_version
    string    作业对应服务的版本号
  service_title.zh
    string    作业对应服务的中文标题
  service_title.en
    string    作业对应服务的英文标题
  edge_pool_id
    string    仅边缘作业会出现，作业运行所在的边缘运行池ID
  resource_order_id
    string    作业指定的算法能力包包周期订单ID
  created_at
    string    作业创建的时间
  updated_at
    string    作业最近一次状态更新的时间
  state
    string    作业当前的状态，分别为PENDING（等待中），RECOVERING（恢复中），STARTING（启动中），UPGRADING（升级中），CREATE_FAILED（创建失败），START_FAILED（启动失败），RUNNING（运行中），STOPPING（停止中），STOPPED（已停止），ABNORMAL（异常），SUCCEEDED（运行成功），FAILED（运行失败），DELETING（删除中），FREEZING（冻结中），FROZEN（已冻结）
  status
    string    作业状态的详情信息，仅部分状态会有详情信息
  error.code
    string    算法服务定义的错误码
  error.message
    string    算法服务反馈的错误信息
  timing_status
    string    计划任务的状态，分别为ACTIVATED（激活），INACTIVATED（未激活）
  timing.type
    string    计划任务的类型，使用计划任务时必填。可选类型分别为once（仅执行一次），daily（每日执行），weekly（每周执行），monthly（每月执行）。
  timing.timezone
    string    用户所处的时区，使用计划任务时必填。精确到分钟。
  timing.days_of_week.[N]
    array<integer>    作业会在一周的哪几天执行，当且仅当计划任务类型为weekly时，该字段需填且必填。1~7分别指代星期一至星期日。
  timing.days_of_month.[N]
    array<integer>    作业会在一个月的哪几天执行，当且仅当计划任务类型为monthly时，该字段需填且必填。1~31分别指代一个月中的1日至31日。
  timing.date
    string    作业的执行日。当且仅当计划任务类型为once且为频率模式时，该字段需填且必填。格式形如yyyy-MM-dd。
  timing.periods.[N].begin_at
    string    单个时间段执行的起始时间，和end_at需成对出现。计划任务类型为once时，格式为yyyy-MM-ddThh:mm:ss，其余计划任务类型时，格式为hh:mm:ss。
  timing.periods.[N].end_at
    string    单个时间段执行的结束时间，和begin_at需成对出现。计划任务类型为once时，格式为yyyy-MM-ddThh:mm:ss，其余计划任务类型时，格式为hh:mm:ss。
  timing.frequency.interval
    integer    相邻两次执行之间的间隔，频率模式必填。取值范围在5~720之间，单位：分钟。
  timing.frequency.duration
    integer    单次执行的运行时长，频率模式必填。取值范围在5~720之间，单位：分钟。
  timing.frequency.begin_at
    string    单日内执行的起始时间，选填。格式形如hh:mm:ss。
  timing.frequency.end_at
    string    单日内执行的结束时间，选填。格式形如hh:mm:ss。
  input.type
    string    作业的输入类型，必填。可选类型有obs（对象存储服务存储的文件），vis（视频接入服务的视频流），url（指定的文件地址或取流地址），edgecamera（绑定在IEF的边缘摄像头），edgerestful（从自定义的流媒体服务器通过Restful接口获取取流地址），vcn（VCN设备）。
  input.data.[N].stream_name
    string    VIS的视频流名称，当输入为vis类型时必填。
  input.data.[N].bucket
    string    OBS桶名，当输入为obs类型时必填。
  input.data.[N].path
    string    OBS的路径，当输入为obs类型时必填。
  input.data.[N].url
    string    url输入源的地址或者获取视频流地址的restful请求地址，当输入为url类型或者edgerestful类型时必填。长度不超过1000。
  input.data.[N].headers
    object    获取视频流地址的restful请求携带的请求头，当输入为edgerestful类型时可选。整体呈json格式，以键值对的形式表示请求头和取值，最多允许10组。
  input.data.[N].certificate_check
    boolean    是否需要对https请求进行证书校验，当输入为edgerestful类型时必填。取值为true或者false。
  input.data.[N].rtsp_path_in_response
    string    restful请求返回的body中，视频流地址的路径，当输入为edgerestful类型时必填。长度不超过1024。
  input.data.[N].node_id
    string    IEF节点的ID，仅部分服务在输入类型为edgerestful或vcn时需填且必填。
  input.data.[N].device_id
    string    VCN设备ID，当输入为vcn类型时必填。
  input.data.[N].stream_type
    integer    准备进行分析的码流，当输入为vcn类型时选填。取值范围为1~3，其中1代表主码流，2代表子码流1,3代表子码流2。
  input.data.[N].id
    string    IEF挂载的边缘设备的ID，当输入为edgecamera类型时必填。
  input.vcn.ip
    string    VCN服务器的IP地址，仅输入类型为vcn时需填且必填。
  input.vcn.port
    integer    VCN服务器的端口号，仅输入类型为vcn时需填且必填。
  input.vcn.username
    string    VCN服务器的账号名，仅输入类型为vcn时需填且必填。
  input.vcn.password
    string    VCN服务器的与账号对应的密码，仅输入类型为vcn时需填且必填。
  output.obs.bucket
    string    OBS桶名，选用obs类型输出时必填。
  output.obs.path
    string    OBS的路径，选用obs类型输出时必填。
  output.obs.data_category.[N]
    array<string>    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
  output.dis.stream_name
    string    DIS流名称，选用dis类型输出时必填。
  output.dis.data_category.[N]
    array<string>    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
  output.webhook.url
    string    结果回调地址，选用webhook类型输出时必填。
  output.webhook.headers
    object    结果回调时需要携带的请求头，选用webhook类型输出时必填。整体呈json格式，以键值对的形式表示请求头和取值，至少1组，至多10组。
  output.webhook.data_category.[N]
    array<string>    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
  output.hosting.obs.[N].bucket
    string    结果文件result.json所在的OBS桶
  output.hosting.obs.[N].path
    string    结果文件result.json所在的路径
  output.hosting.result_json_overdue_at
    integer    作业结果文件的过期时间
  output.hosting.data_category.[N]
    array<string>    作业输出数据类别的列表，当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据，部分服务需要
  output.localpath.mount_source_path
    string    挂载的源路径，存放作业运行结果的路径，选用localpath类型输出时必填。必须为linux路径，且为选用的边缘运行池挂载路径的子路径，长度不超过255。
  output.localpath.data_category.[N]
    array<string>    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
  service_config.common
    object    作业运行时指定的具体的算法配置项，部分服务需填且必填。整体呈json格式，具体配置项参见相应算法服务的说明。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2021-01-01T00:00:00Z",
  "creator": "user_test",
  "description": "hello world",
  "edge_pool_id": "549cxxxxxxxxxxxxxxxxxxxxxx77a2a5",
  "id": "53e4xxxxxxxxxxxxxxxxxxxxxxb55b3e",
  "input": {
    "data": [
      {
        "id": "dd8xxxxx-xxxx-xxxx-xxxx-xxxxxx2f5bcb"
      }
    ],
    "type": "edgecamera"
  },
  "name": "task-test",
  "output": {
    "dis": {
      "stream_name": "dis-test"
    }
  },
  "project_id": "b722xxxxxxxxxxxxxxxxxxxxxxeb4674",
  "service_config": {
    "common": {
      "image_compression_ratio": 90,
      "render_result_sw": 0,
      "video_sampling_interval": 1
    }
  },
  "service_name": "face-detect",
  "service_title": {
    "en": "Face Detect",
    "zh": "人脸识别"
  },
  "service_version": "1.0",
  "state": "RUNNING",
  "updated_at": "2021-01-01T00:00:10Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IVA.0004",
  "error_msg": "The request param is invalid. parameter [task_id] does not match ^[0-9a-f]{32}|task\\w{8}$."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IVA.0005",
  "error_msg": "The requested resource is NOT found. Service face-detect not found."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
