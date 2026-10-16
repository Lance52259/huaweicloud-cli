# ShowOrder

客户查询服务单详情

- 云服务：DCOS（DCOS）
- 接口版本：v1
- 请求方式：`GET /v1/orders/{{number}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --number
    required    string    path    服务单号。
```

## 请求示例

```bash
hcloud DCOS ShowOrder --cli-profile=profileName --number=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  number
    string    服务单号
  title
    string    标题
  type
    string    服务单类型:IDC运维 设备运维 设备检查 客户陪同
  sub_type
    string    具体操作类型:设备物理上下电
  model_code
    string    服务单类型编码
  operation_objects.[N].type
    string    对象类型
  operation_objects.[N].room_code
    string    机房编码
  operation_objects.[N].rack_code
    string    机柜编码
  operation_objects.[N].u_position
    string    u位
  operation_objects.[N].sn
    string    sn
  operation_objects.[N].port_or_slot
    string    端口号或槽口号
  operation_attachments.[N].file_name
    string    用户上传附件名称
  operation_attachments.[N].file_id
    string    用户上传附件唯一id
  operation_attachments.[N].file_type
    string    文件类型
  operation_attachments.[N].size
    integer    用户上传附件大小
  access_whitelist.start_time
    string    开始时间
  access_whitelist.end_time
    string    结束时间
  access_whitelist.reason
    string    原因
  access_whitelist.reason_supplement
    string    原因补充
  access_whitelist.scope
    string    作业范围
  access_whitelist.room_code
    string    机房编码
  access_whitelist.whitelist.[N].name
    string    人员姓名
  access_whitelist.whitelist.[N].certificate_no_top
    string    证件号前三位
  access_whitelist.whitelist.[N].certificate_no_last
    string    证件号后四位
  access_whitelist.whitelist.[N].country_code
    string    手机国际码
  access_whitelist.whitelist.[N].phone
    string    电话
  access_whitelist.whitelist.[N].work_unit
    string    单位
  access_whitelist.whitelist.[N].remarks
    string    备注
  delivery_info.type
    string    类型，收货/发货
  delivery_info.start_time
    string    起始时间，UTC格式
  delivery_info.end_time
    string    结束时间，UTC格式
  delivery_info.room_code
    string    机房编码
  delivery_info.contacts.[N].name
    string    人员姓名
  delivery_info.contacts.[N].certificate_no_top
    string    证件号前三位
  delivery_info.contacts.[N].certificate_no_last
    string    证件号后四位
  delivery_info.contacts.[N].country_code
    string    手机国际码
  delivery_info.contacts.[N].phone
    string    电话
  delivery_info.contacts.[N].work_unit
    string    单位
  delivery_info.contacts.[N].remarks
    string    备注
  delivery_info.assets.[N].type
    string    资产类型；服务器设备/网络设备/配件/耗材/其他
  delivery_info.assets.[N].amount
    integer    数量
  delivery_info.assets.[N].remarks
    string    备注
  additional_attachments.[N].file_name
    string    用户上传附件名称
  additional_attachments.[N].file_id
    string    用户上传附件唯一id
  additional_attachments.[N].file_type
    string    文件类型
  additional_attachments.[N].size
    integer    用户上传附件大小
  additional_content
    string    补充说明
  country_code
    string    手机国际码
  phone
    string    联系电话
  stage
    string    当前阶段.DRAFT草稿、SUMMITED服务申请、IN_PROGRESS服务处理中、ACCEPTANCE服务验收、CLOSED服务关闭
  status
    string    当前状态
  logs.[N].stage
    string    阶段
  logs.[N].handler
    string    处理人
  logs.[N].time
    string    处理时间
  logs.[N].action
    string    处理动作
  logs.[N].description
    string    处理说明
  logs.[N].status
    string    状态
  logs.[N].attachments.[N].file_name
    string    用户上传附件名称
  logs.[N].attachments.[N].file_id
    string    用户上传附件唯一id
  logs.[N].attachments.[N].file_type
    string    文件类型
  logs.[N].attachments.[N].size
    integer    用户上传附件大小
  fields.[N].field_code
    string    字段编码
  fields.[N].field_value
    object    字段值
  applicant
    string    申请人
  is_accept_terms
    boolean    是否同意服务条款
  create_time
    string    申请时间/创建时间
  verification.result
    string    服务情况，正常或异常
  verification.details.devices.[N].type
    string    对象类型
  verification.details.devices.[N].room_code
    string    机房编码
  verification.details.devices.[N].rack_code
    string    机柜编码
  verification.details.devices.[N].u_position
    string    u位
  verification.details.devices.[N].sn
    string    sn
  verification.details.devices.[N].port_or_slot
    string    端口号或槽口号
  verification.details.devices.[N].task_status
    string    成功或异常
  verification.details.devices.[N].description
    string    异常原因
  verification.details.assets.[N].type
    string    资产类型；服务器设备/网络设备/配件/耗材/其他
  verification.details.assets.[N].amount
    integer    数量
  verification.details.assets.[N].remarks
    string    备注
  verification.details.assets.[N].task_status
    string    成功或异常
  verification.details.assets.[N].description
    string    异常原因
  verification.details.contacts.[N].name
    string    人员姓名
  verification.details.contacts.[N].certificate_no_top
    string    证件号前三位
  verification.details.contacts.[N].certificate_no_last
    string    证件号后四位
  verification.details.contacts.[N].country_code
    string    手机国际码
  verification.details.contacts.[N].phone
    string    电话
  verification.details.contacts.[N].work_unit
    string    单位
  verification.details.contacts.[N].remarks
    string    备注
  verification.details.contacts.[N].task_status
    string    状态
  verification.details.contacts.[N].description
    string    描述
  verification.attachments.[N].file_name
    string    用户上传附件名称
  verification.attachments.[N].file_id
    string    用户上传附件唯一id
  verification.attachments.[N].file_type
    string    文件类型
  verification.attachments.[N].size
    integer    用户上传附件大小
  verification.comments
    string    客户验收意见说明
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
""
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
