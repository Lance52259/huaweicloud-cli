# SaveOrder

客户创建服务单

- 云服务：DCOS（DCOS）
- 接口版本：v1
- 请求方式：`POST /v1/orders/save`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --is_accept_terms
    required    boolean    body    是否同意服务条款
  --model_code
    required    string    body    服务单类型编码
  --title
    required    string    body    标题
  --access_whitelist.end_time
    optional    string    body    结束时间
  --access_whitelist.reason
    optional    string    body    原因
  --access_whitelist.reason_supplement
    optional    string    body    原因补充
  --access_whitelist.room_code
    optional    string    body    机房编码
  --access_whitelist.scope
    optional    string    body    作业范围
  --access_whitelist.start_time
    optional    string    body    开始时间
  --access_whitelist.whitelist.[N].certificate_no_last
    optional    string    body    证件号后四位
  --access_whitelist.whitelist.[N].certificate_no_top
    optional    string    body    证件号前三位
  --access_whitelist.whitelist.[N].country_code
    optional    string    body    手机国际码
  --access_whitelist.whitelist.[N].name
    optional    string    body    人员姓名
  --access_whitelist.whitelist.[N].phone
    optional    string    body    电话
  --access_whitelist.whitelist.[N].remarks
    optional    string    body    备注
  --access_whitelist.whitelist.[N].work_unit
    optional    string    body    单位
  --additional_attachments.[N].file_id
    optional    string    body    用户上传附件唯一id
  --additional_attachments.[N].file_name
    optional    string    body    用户上传附件名称
  --additional_attachments.[N].file_type
    optional    string    body    文件类型
  --additional_attachments.[N].size
    optional    integer    body    用户上传附件大小
  --additional_content
    optional    string    body    补充说明
  --country_code
    optional    string    body    手机国际码
  --delivery_info.assets.[N].amount
    optional    integer    body    数量
  --delivery_info.assets.[N].remarks
    optional    string    body    备注
  --delivery_info.assets.[N].type
    optional    string    body    资产类型；服务器设备/网络设备/配件/耗材/其他
  --delivery_info.contacts.[N].certificate_no_last
    optional    string    body    证件号后四位
  --delivery_info.contacts.[N].certificate_no_top
    optional    string    body    证件号前三位
  --delivery_info.contacts.[N].country_code
    optional    string    body    手机国际码
  --delivery_info.contacts.[N].name
    optional    string    body    人员姓名
  --delivery_info.contacts.[N].phone
    optional    string    body    电话
  --delivery_info.contacts.[N].remarks
    optional    string    body    备注
  --delivery_info.contacts.[N].work_unit
    optional    string    body    单位
  --delivery_info.end_time
    optional    string    body    结束时间，UTC格式
  --delivery_info.room_code
    optional    string    body    机房编码
  --delivery_info.start_time
    optional    string    body    起始时间，UTC格式
  --delivery_info.type
    optional    string    body    类型，收货/发货
  --fields.[N].field_code
    optional    string    body    字段编码
  --fields.[N].field_value
    optional    object    body    字段值
  --number
    optional    string    body    服务单号，修改已保存的草稿时使用
  --operation_attachments.[N].file_id
    optional    string    body    用户上传附件唯一id
  --operation_attachments.[N].file_name
    optional    string    body    用户上传附件名称
  --operation_attachments.[N].file_type
    optional    string    body    文件类型
  --operation_attachments.[N].size
    optional    integer    body    用户上传附件大小
  --operation_objects.[N].port_or_slot
    optional    string    body    端口号或槽口号
  --operation_objects.[N].rack_code
    optional    string    body    机柜编码
  --operation_objects.[N].room_code
    optional    string    body    机房编码
  --operation_objects.[N].sn
    optional    string    body    sn
  --operation_objects.[N].type
    optional    string    body    对象类型
  --operation_objects.[N].u_position
    optional    string    body    u位
  --phone
    optional    string    body    联系电话
```

## 请求示例

1. 执行 `hcloud DCOS SaveOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCOS SaveOrder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_whitelist": {
      "end_time": "value",
      "reason": "value",
      "reason_supplement": "value",
      "room_code": "value",
      "scope": "value",
      "start_time": "value",
      "whitelist": [
        {
          "certificate_no_last": "value",
          "certificate_no_top": "value",
          "country_code": "value",
          "name": "value",
          "phone": "value",
          "remarks": "value",
          "work_unit": "value"
        }
      ]
    },
    "additional_attachments": [
      {
        "file_id": "value",
        "file_name": "value",
        "file_type": "value",
        "size": 1
      }
    ],
    "additional_content": "value",
    "country_code": "value",
    "delivery_info": {
      "assets": [
        {
          "amount": 1,
          "remarks": "value",
          "type": "value"
        }
      ],
      "contacts": [
        {
          "certificate_no_last": "value",
          "certificate_no_top": "value",
          "country_code": "value",
          "name": "value",
          "phone": "value",
          "remarks": "value",
          "work_unit": "value"
        }
      ],
      "end_time": "value",
      "room_code": "value",
      "start_time": "value",
      "type": "value"
    },
    "fields": [
      {
        "field_code": "value",
        "field_value": "value"
      }
    ],
    "is_accept_terms": true,
    "model_code": "value",
    "number": "value",
    "operation_attachments": [
      {
        "file_id": "value",
        "file_name": "value",
        "file_type": "value",
        "size": 1
      }
    ],
    "operation_objects": [
      {
        "port_or_slot": "value",
        "rack_code": "value",
        "room_code": "value",
        "sn": "value",
        "type": "value",
        "u_position": "value"
      }
    ],
    "phone": "value",
    "title": "value"
  }
}
```

```bash
hcloud DCOS SaveOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    标识
  ret_status
    string    状态，successful/error
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
""
```
### 错误响应示例（HTTP 400）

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
