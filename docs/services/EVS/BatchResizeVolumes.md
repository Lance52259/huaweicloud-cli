# BatchResizeVolumes

对按需或者包周期云硬盘进行批量扩容。
[在批量扩容存在包周期云硬盘的场景下：](tag:hws)
- [如果您需要查看订单可用的优惠券，请参考"[查询订单可用优惠券](https://support.huaweicloud.com/api-oce/zh-cn_topic_0092953630.html)"。](tag:hws)
- [如果您需要支付订单，请参考"[支付包周期产品订单](https://support.huaweicloud.com/api-oce/api_order_00030.html)"。](tag:hws)
- [如果您需要退订该包周期资源，请参考“[退订包周期资源](https://support.huaweicloud.com/api-oce/zh-cn_topic_0082522030.html)”。](tag:hws)

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v5/{{project_id}}/volumes/batch-extend`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volumes.[N].id
    required    string    body    The disk ID.
  --volumes.[N].new_size
    required    integer    body    The new disk size, in GiB. This parameter value must be greater than the original disk size and less than the maximum size allowed for a disk.
    The maximum disk size:
    - Data disk: 32,768 GiB
    - System disk: 1,024 GiB
  --bss_param.cloud_service_console_url
    optional    string    body    The URL used to switch to the cloud service console to view information after the subscription is complete.
  --bss_param.is_auto_pay
    optional    string    body    Whether to pay immediately. This parameter is valid only when the disk is billed on a yearly/monthly basis. The default value is **false**.
    Values:
    - **true**: An order is immediately paid from the account balance.
    - **false**: An order is not paid immediately after being created.
  --bss_param.order_id
    optional    string    body    The order ID. This parameter is returned when the disk is billed on a yearly/monthly basis.> > > If you need to pay for the order, see "Paying for the Order of Yearly/Monthly Resources."
  --bss_param.promotion_info
    optional    string    body    The discount information.
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EVS BatchResizeVolumes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS BatchResizeVolumes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bss_param": {
      "cloud_service_console_url": "string",
      "is_auto_pay": "false",
      "order_id": "string",
      "promotion_info": "string"
    },
    "volumes": [
      {
        "id": "string",
        "new_size": 0
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EVS BatchResizeVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务ID，云硬盘为按需计费时返回该参数。
    > 说明：
    > 
    > 如果需要查询job的状态，请参考："[查询job的状态](https://support.huaweicloud.com/api-evs/evs_04_0054.html)"。
  order_id
    string    订单ID，云硬盘为包周期计费时返回该参数。
    > 说明：
    > 
    > - 如果您需要支付订单，请参考："[支付包周期产品订单](https://support.huaweicloud.com/api-oce/zh-cn_topic_0075746561.html)"。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b",
  "order_id": "CS2301051020S361R"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
