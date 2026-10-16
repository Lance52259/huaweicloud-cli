# ListTasksDetails

该接口用于获取服务作业列表

- 云服务：VAS（VAS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/services/{{service_name}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_name
    required    string    path    服务名称
  --created_since
    optional    integer    query    目标服务作业的创建起始时间
  --created_until
    optional    integer    query    目标服务作业的创建截止时间
  --id_like
    optional    string    query    目标服务作业的ID，支持模糊匹配
  --limit
    optional    integer    query    展示服务作业的数量
  --name_like
    optional    string    query    目标服务作业的名称，支持模糊匹配
  --offset
    optional    integer    query    首个展示的服务作业的偏移量
  --order
    optional    string    query    展示服务作业时的排序字段和顺序，分别为name:ASC（按名称顺序排序），name:DESC（按名称倒序排序），created_at:ASC（按创建时间正序排序），created_at:DESC（按创建时间倒序排序），updated_at:ASC（按更新时间正序排序），updated_at:DESC（按更新时间倒序排序）
  --service_version
    optional    string    query    目标服务作业对应的服务版本号
  --state
    optional    string    query    目标服务作业的状态，分别为PENDING（等待中），RECOVERING（恢复中），STARTING（启动中），UPGRADING（升级中），CREATE_FAILED（创建失败），START_FAILED（启动失败），RUNNING（运行中），STOPPING（停止中），STOPPED（已停止），ABNORMAL（异常），SUCCEEDED（运行成功），FAILED（运行失败），DELETING（删除中），FREEZING（冻结中），FROZEN（已冻结）
```

## 请求示例

1. 执行 `hcloud VAS ListTasksDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VAS ListTasksDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "service_name": "value"
  },
  "query": {
    "created_since": 1,
    "created_until": 1,
    "id_like": "value",
    "limit": 1,
    "name_like": "value",
    "offset": 1,
    "order": "value",
    "service_version": "value",
    "state": "value"
  }
}
```

```bash
hcloud VAS ListTasksDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    符合检索条件的总条目数
  tasks.[N].id
    string    作业ID
  tasks.[N].name
    string    作业的名称
  tasks.[N].creator
    string    作业创建者的用户名
  tasks.[N].project_id
    string    作业创建者的项目ID
  tasks.[N].description
    string    作业的描述
  tasks.[N].service_name
    string    作业对应服务的名称
  tasks.[N].service_version
    string    作业对应服务的版本号
  tasks.[N].service_title.zh
    string    作业对应服务的中文标题
  tasks.[N].service_title.en
    string    作业对应服务的英文标题
  tasks.[N].edge_pool_id
    string    仅边缘作业会出现，作业运行所在的边缘运行池ID
  tasks.[N].resource_order_id
    string    作业指定的算法能力包包周期订单ID
  tasks.[N].created_at
    string    作业创建的时间
  tasks.[N].updated_at
    string    作业最近一次状态更新的时间
  tasks.[N].state
    string    作业当前的状态，分别为PENDING（等待中），RECOVERING（恢复中），STARTING（启动中），UPGRADING（升级中），CREATE_FAILED（创建失败），START_FAILED（启动失败），RUNNING（运行中），STOPPING（停止中），STOPPED（已停止），ABNORMAL（异常），SUCCEEDED（运行成功），FAILED（运行失败），DELETING（删除中），FREEZING（冻结中），FROZEN（已冻结）
  tasks.[N].status
    string    作业状态的详情信息，仅部分状态会有详情信息
  tasks.[N].error.code
    string    算法服务定义的错误码
  tasks.[N].error.message
    string    算法服务反馈的错误信息
  tasks.[N].timing_status
    string    计划任务的状态，分别为ACTIVATED（激活），INACTIVATED（未激活）
  tasks.[N].timing.type
    string    计划任务的类型，使用计划任务时必填。可选类型分别为once（仅执行一次），daily（每日执行），weekly（每周执行），monthly（每月执行）。
  tasks.[N].timing.timezone
    string    用户所处的时区，使用计划任务时必填。精确到分钟。
  tasks.[N].timing.days_of_week.[N]
    array<integer>    作业会在一周的哪几天执行，当且仅当计划任务类型为weekly时，该字段需填且必填。1~7分别指代星期一至星期日。
  tasks.[N].timing.days_of_month.[N]
    array<integer>    作业会在一个月的哪几天执行，当且仅当计划任务类型为monthly时，该字段需填且必填。1~31分别指代一个月中的1日至31日。
  tasks.[N].timing.date
    string    作业的执行日。当且仅当计划任务类型为once且为频率模式时，该字段需填且必填。格式形如yyyy-MM-dd。
  tasks.[N].timing.periods.[N].begin_at
    string    单个时间段执行的起始时间，和end_at需成对出现。计划任务类型为once时，格式为yyyy-MM-ddThh:mm:ss，其余计划任务类型时，格式为hh:mm:ss。
  tasks.[N].timing.periods.[N].end_at
    string    单个时间段执行的结束时间，和begin_at需成对出现。计划任务类型为once时，格式为yyyy-MM-ddThh:mm:ss，其余计划任务类型时，格式为hh:mm:ss。
  tasks.[N].timing.frequency.interval
    integer    相邻两次执行之间的间隔，频率模式必填。取值范围在5~720之间，单位：分钟。
  tasks.[N].timing.frequency.duration
    integer    单次执行的运行时长，频率模式必填。取值范围在5~720之间，单位：分钟。
  tasks.[N].timing.frequency.begin_at
    string    单日内执行的起始时间，选填。格式形如hh:mm:ss。
  tasks.[N].timing.frequency.end_at
    string    单日内执行的结束时间，选填。格式形如hh:mm:ss。
  tasks.[N].input.type
    string    作业的输入类型，必填。可选类型有obs（对象存储服务存储的文件），vis（视频接入服务的视频流），url（指定的文件地址或取流地址），edgecamera（绑定在IEF的边缘摄像头），edgerestful（从自定义的流媒体服务器通过Restful接口获取取流地址），vcn（VCN设备）。
  tasks.[N].input.data.[N].stream_name
    string    VIS的视频流名称，当输入为vis类型时必填。
  tasks.[N].input.data.[N].bucket
    string    OBS桶名，当输入为obs类型时必填。
  tasks.[N].input.data.[N].path
    string    OBS的路径，当输入为obs类型时必填。
  tasks.[N].input.data.[N].url
    string    url输入源的地址或者获取视频流地址的restful请求地址，当输入为url类型或者edgerestful类型时必填。长度不超过1000。
  tasks.[N].input.data.[N].headers
    object    获取视频流地址的restful请求携带的请求头，当输入为edgerestful类型时可选。整体呈json格式，以键值对的形式表示请求头和取值，最多允许10组。
  tasks.[N].input.data.[N].certificate_check
    boolean    是否需要对https请求进行证书校验，当输入为edgerestful类型时必填。取值为true或者false。
  tasks.[N].input.data.[N].rtsp_path_in_response
    string    restful请求返回的body中，视频流地址的路径，当输入为edgerestful类型时必填。长度不超过1024。
  tasks.[N].input.data.[N].node_id
    string    IEF节点的ID，仅部分服务在输入类型为edgerestful或vcn时需填且必填。
  tasks.[N].input.data.[N].device_id
    string    VCN设备ID，当输入为vcn类型时必填。
  tasks.[N].input.data.[N].stream_type
    integer    准备进行分析的码流，当输入为vcn类型时选填。取值范围为1~3，其中1代表主码流，2代表子码流1,3代表子码流2。
  tasks.[N].input.data.[N].id
    string    IEF挂载的边缘设备的ID，当输入为edgecamera类型时必填。
  tasks.[N].input.vcn.ip
    string    VCN服务器的IP地址，仅输入类型为vcn时需填且必填。
  tasks.[N].input.vcn.port
    integer    VCN服务器的端口号，仅输入类型为vcn时需填且必填。
  tasks.[N].input.vcn.username
    string    VCN服务器的账号名，仅输入类型为vcn时需填且必填。
  tasks.[N].input.vcn.password
    string    VCN服务器的与账号对应的密码，仅输入类型为vcn时需填且必填。
  tasks.[N].output.obs.bucket
    string    OBS桶名，选用obs类型输出时必填。
  tasks.[N].output.obs.path
    string    OBS的路径，选用obs类型输出时必填。
  tasks.[N].output.obs.data_category.[N]
    array<string>    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
  tasks.[N].output.dis.stream_name
    string    DIS流名称，选用dis类型输出时必填。
  tasks.[N].output.dis.data_category.[N]
    array<string>    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
  tasks.[N].output.webhook.url
    string    结果回调地址，选用webhook类型输出时必填。
  tasks.[N].output.webhook.headers
    object    结果回调时需要携带的请求头，选用webhook类型输出时必填。整体呈json格式，以键值对的形式表示请求头和取值，至少1组，至多10组。
  tasks.[N].output.webhook.data_category.[N]
    array<string>    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
  tasks.[N].output.hosting.obs.[N].bucket
    string    结果文件result.json所在的OBS桶
  tasks.[N].output.hosting.obs.[N].path
    string    结果文件result.json所在的路径
  tasks.[N].output.hosting.result_json_overdue_at
    integer    作业结果文件的过期时间
  tasks.[N].output.hosting.data_category.[N]
    array<string>    作业输出数据类别的列表，当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据，部分服务需要
  tasks.[N].output.localpath.mount_source_path
    string    挂载的源路径，存放作业运行结果的路径，选用localpath类型输出时必填。必须为linux路径，且为选用的边缘运行池挂载路径的子路径，长度不超过255。
  tasks.[N].output.localpath.data_category.[N]
    array<string>    作业输出数据类别的列表，选填，仅部分服务需要。当输出类型下有这个列表时，表示希望这个输出类型下存放dataCategory列表内的数据。
  tasks.[N].service_config.common
    object    作业运行时指定的具体的算法配置项，部分服务需填且必填。整体呈json格式，具体配置项参见相应算法服务的说明。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "tasks": [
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
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IVA.0004",
  "error_msg": "The request param is invalid. The param [state] should be one of [PENDING, RECOVERING, STARTING, UPGRADING, CREATE_FAILED, START_FAILED, RUNNING, STOPPING, STOPPED, ABNORMAL, SUCCEEDED, FAILED, DELETING, FREEZING, FROZEN]"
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
