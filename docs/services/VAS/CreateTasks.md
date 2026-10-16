# CreateTasks

该接口用于创建服务作业

- 云服务：VAS（VAS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/services/{{service_name}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_name
    required    string    path    服务名称
  --input.type
    required    string    body    作业的输入类型，必填。可选类型有obs（对象存储服务存储的文件），vis（视频接入服务的视频流），url（指定的文件地址或取流地址），edgecamera（绑定在IEF的边缘摄像头），edgerestful（从自定义的流媒体服务器通过Restful接口获取取流地址），vcn（VCN设备）。
  --name
    required    string    body    作业的名称，必填。仅能包含汉字、字母、数字、中划线和下划线，长度介于1~100之间。
  --service_version
    required    string    body    作业对应服务的版本号，必填。由两个介于0~999的整数和一个点号分隔符组成。
  --description
    optional    string    body    作业的描述，选填。长度不超过500。
  --edge_pool_id
    optional    string    body    作业运行指定的边缘运行池ID，仅边缘场景需填且必填。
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
  --input.vcn.ip
    optional    string    body    VCN服务器的IP地址，仅输入类型为vcn时需填且必填。
  --input.vcn.password
    optional    string    body    VCN服务器的与账号对应的密码，仅输入类型为vcn时需填且必填。
  --input.vcn.port
    optional    integer    body    VCN服务器的端口号，仅输入类型为vcn时需填且必填。
  --input.vcn.username
    optional    string    body    VCN服务器的账号名，仅输入类型为vcn时需填且必填。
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
  --resource_order_id
    optional    string    body    作业指定的算法能力包包周期订单ID，仅部分服务需填且必填。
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

1. 执行 `hcloud VAS CreateTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VAS CreateTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "edge_pool_id": "value",
    "input": {
      "data": [
        {
          "bucket": "value",
          "certificate_check": true,
          "device_id": "value",
          "headers": "value",
          "id": "value",
          "node_id": "value",
          "path": "value",
          "rtsp_path_in_response": "value",
          "stream_name": "value",
          "stream_type": 1,
          "url": "value"
        }
      ],
      "type": "value",
      "vcn": {
        "ip": "value",
        "password": "value",
        "port": 1,
        "username": "value"
      }
    },
    "name": "value",
    "output": {
      "dis": {
        "data_category": [
          {}
        ],
        "stream_name": "value"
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
        "mount_source_path": "value"
      },
      "obs": {
        "bucket": "value",
        "data_category": [
          {}
        ],
        "path": "value"
      },
      "webhook": {
        "data_category": [
          {}
        ],
        "headers": "value",
        "url": "value"
      }
    },
    "resource_order_id": "value",
    "service_config": {
      "common": "value"
    },
    "service_version": "value",
    "timing": {
      "date": "value",
      "days_of_month": [
        {}
      ],
      "days_of_week": [
        {}
      ],
      "frequency": {
        "begin_at": "value",
        "duration": 1,
        "end_at": "value",
        "interval": 1
      },
      "periods": [
        {
          "begin_at": "value",
          "end_at": "value"
        }
      ],
      "timezone": "value",
      "type": "value"
    }
  },
  "path": {
    "project_id": "value",
    "service_name": "value"
  }
}
```

```bash
hcloud VAS CreateTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  [N].id
    string    创建出的服务作业ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
[
  {
    "id": "53e4xxxxxxxxxxxxxxxxxxxxxxb55b3e"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IVA.0004",
  "error_msg": "The request param is invalid. The field [input] is required and cannot be empty."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IVA.0005",
  "error_msg": "The requested resource is NOT found. Service face-detect/1.0 not found."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
