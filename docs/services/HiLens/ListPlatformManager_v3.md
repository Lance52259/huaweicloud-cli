# ListPlatformManager

获取平台管理费列表

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v1/{{project_id}}/platform-manager/orders`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --device_type
    optional    string    query    设备类别：lite_device轻量型设备，small_device小型设备，large_device大型设备，large_device_cpu CPU大型设备， large_device_gpu_npu CPU,NPU大型设备
  --id
    optional    string    query    订单Id，可以根据订单Id查询
  --limit
    optional    integer    query    每页显示的条目数量，取值范围1~100，默认为100
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
  --type
    optional    string    query    运行服务费类别，专业版为running_service，标准版为development_service
```

## 请求示例

1. 执行 `hcloud HiLens ListPlatformManager/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens ListPlatformManager/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "device_type": "value",
    "id": "value",
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud HiLens ListPlatformManager/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    订单总数
  data.[N].amount
    integer    订单数量
  data.[N].used_amount
    integer    订到已使用数量
  data.[N].cbc_order_id
    string    cbc订单Id
  data.[N].device_type
    string    设备类别
  data.[N].id
    string    订单Id
  data.[N].order_update_time
    string    订单更新时间
  data.[N].status
    integer    订单状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\"amount\":8,\"used_amount\":8,\"cbc_order_id\":\"CS2206162026R8ZP1\",\"device_type\":\"large_device_gpu_npu\",\"id\":\"ac1443565e784f22a2a8c98c4ee261a1\",\"order_update_time\":\"2022-06-16 20:27:07 GMT+08:00\",\"status\":0},{\"amount\":2,\"used_amount\":0,\"cbc_order_id\":\"CS2206161805TC0P0\",\"device_type\":\"large_device_gpu_npu\",\"id\":\"53a1126f3d684acba3e37c3696ee2d72\",\"order_update_time\":\"2022-06-16 18:06:37 GMT+08:00\",\"status\":0},{\"amount\":24,\"used_amount\":24,\"cbc_order_id\":\"CS2206161803S6SRH\",\"device_type\":\"large_device_cpu\",\"id\":\"232034ce1a1442c98ef12b9e0ea5111a\",\"order_update_time\":\"2022-06-16 18:05:09 GMT+08:00\",\"status\":0},{\"amount\":1,\"used_amount\":1,\"cbc_order_id\":\"CS2206021051SXQKC\",\"device_type\":\"lite_device\",\"id\":\"049a2b696d8d4fa19e6836427088a9ea\",\"order_update_time\":\"2022-06-02 10:52:37 GMT+08:00\",\"status\":0},{\"amount\":1,\"used_amount\":0,\"cbc_order_id\":\"CS2206021026FH1ZX\",\"device_type\":\"lite_device\",\"id\":\"0e120a5880ec41eeaf65a119ae4a4de2\",\"order_update_time\":\"2022-06-02 10:44:15 GMT+08:00\",\"status\":0},{\"amount\":1,\"used_amount\":0,\"cbc_order_id\":\"CS2205301614F76C9\",\"device_type\":\"large_device_cpu\",\"id\":\"159c961d161d4fea8e0ed16df4168bbe\",\"order_update_time\":\"2022-05-30 16:15:25 GMT+08:00\",\"status\":0},{\"amount\":1,\"used_amount\":1,\"cbc_order_id\":\"CS2205301556FOOCH\",\"device_type\":\"large_device_gpu_npu\",\"id\":\"1c8b50f05fa542f395be719a42af76a7\",\"order_update_time\":\"2022-05-30 15:57:37 GMT+08:00\",\"status\":0},{\"amount\":603,\"used_amount\":17,\"cbc_order_id\":\"CS2205231956B4O3H\",\"device_type\":\"large_device_cpu\",\"id\":\"6a7e54d49eb74a779b73abdd23ac9a8d\",\"order_update_time\":\"2022-05-25 17:17:11 GMT+08:00\",\"status\":0},{\"amount\":1,\"used_amount\":0,\"cbc_order_id\":\"CS2205231807A3VF7\",\"device_type\":\"large_device_cpu\",\"id\":\"4025f2bdabdc46b394a01f2821320965\",\"order_update_time\":\"2022-05-23 18:08:21 GMT+08:00\",\"status\":0},{\"amount\":1,\"used_amount\":0,\"cbc_order_id\":\"CS22051919463AM11\",\"device_type\":\"large_device_gpu_npu\",\"id\":\"afb958b06d5340889cee75ba2ed298a7\",\"order_update_time\":\"2022-05-19 19:47:15 GMT+08:00\",\"status\":0}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
