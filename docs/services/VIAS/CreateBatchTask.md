# CreateBatchTask

新增批量任务

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/batch-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    任务名称，只能由中文、字母（a～z A～Z）、数字（0～9）、中划线（-）、下划线（_）组成，长度范围为[1，100]
  --service_name
    required    string    body    算法api标识，需要满足正则：^[\u4E00-\u9FA5a-zA-Z0-9_-]{1,100}$。
  --service_version
    required    string    body    服务版本号，输入需要满足正则：^[a-z0-9\.]{3,32}$。
  --batch_input.video_source_group.[N].video_source_group_id
    optional    string    body    视频源分组id
  --batch_input.video_source_group.[N].video_source_list.[N].target_roi
    optional    string    body    roi区域
  --batch_input.video_source_group.[N].video_source_list.[N].video_source_id
    optional    string    body    视频源id
  --config.common
    optional    object    body    任务运行时指定的具体的自定义配置项，由服务发布者定义。整体呈json格式，具体配置项参见相应算法服务的说明
  --description
    optional    string    body    任务的描述，选填。长度不超过500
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

执行 `hcloud VIAS CreateBatchTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIAS CreateBatchTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "batch_input": {
      "video_source_group": [
        {
          "video_source_group_id": "string",
          "video_source_list": [
            {
              "target_roi": "string",
              "video_source_id": "string"
            }
          ]
        }
      ]
    },
    "config": {
      "common": {
        "stream_direct": "reverse"
      }
    },
    "description": "hello world!",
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
    "service_name": "string",
    "service_version": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VIAS CreateBatchTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    作业总数
  failed_count
    integer    失败作业数量
  succeed_count
    integer    成功作业数量
  id
    string    批量作业id
  error_list.[N]
    array<string>    错误信息列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_list": [],
  "failed_count": 0,
  "id": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "succeed_count": 1,
  "total_count": 1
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
