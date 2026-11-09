# SaveOrder

客户创建服务单

- 云服务：DCOS（DCOS）
- 接口版本：v1
- 请求方式：`POST /v1/orders/save`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DCOS SaveOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCOS SaveOrder --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_whitelist": {
      "end_time": "2025-05-13T00:00:00Z",
      "reason": "设备上架/综合布线/设备运维/配件更换/其他",
      "reason_supplement": "string",
      "room_code": "string",
      "scope": "room",
      "start_time": "2025-05-13T00:00:00Z",
      "whitelist": [
        {
          "certificate_no_last": "4567",
          "certificate_no_top": "123",
          "country_code": "+86",
          "name": "张三",
          "phone": "13456788888",
          "remarks": "董事长",
          "work_unit": "好快的快递有限公司"
        }
      ]
    },
    "additional_attachments": [
      {
        "file_id": "string",
        "file_name": "string",
        "file_type": "string",
        "size": 0
      }
    ],
    "additional_content": "补充说明示例：客观原因无法关机，请继续操作。",
    "country_code": "+86",
    "delivery_info": {
      "assets": [
        {
          "amount": 10,
          "remarks": "风扇10个",
          "type": "Accessories"
        }
      ],
      "contacts": [
        {
          "certificate_no_last": "4567",
          "certificate_no_top": "123",
          "country_code": "+86",
          "name": "张三",
          "phone": "13456788888",
          "remarks": "董事长",
          "work_unit": "好快的快递有限公司"
        }
      ],
      "end_time": "string",
      "room_code": "string",
      "start_time": "string",
      "type": "string"
    },
    "fields": [
      {
        "field_code": "string",
        "field_value": {}
      }
    ],
    "is_accept_terms": true,
    "model_code": "model_code_verification",
    "number": "SCR202501010101",
    "operation_attachments": [
      {
        "file_id": "string",
        "file_name": "string",
        "file_type": "string",
        "size": 0
      }
    ],
    "operation_objects": [
      {
        "port_or_slot": "23456",
        "rack_code": "rack_001",
        "room_code": "dc_001",
        "sn": "sn123456",
        "type": "rack",
        "u_position": "3"
      }
    ],
    "phone": 18888888888,
    "title": "设备上下电-墨西哥XX机房"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCOS SaveOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
