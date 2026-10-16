# ResizeVolume

对按需或者包周期云硬盘进行扩容。
在扩容包周期云硬盘的场景下：
- 如果您需要查看订单可用的优惠券，请参考"[查询订单可用优惠券](https://support.huaweicloud.com/api-oce/zh-cn_topic_0092953630.html)"。
- 如果您需要支付订单，请参考"[支付包周期产品订单](https://support.huaweicloud.com/api-oce/zh-cn_topic_0075746561.html)"。
- 如果您需要查询订单的资源开通详情，请参考"[查询订单的资源开通详情](https://support.huaweicloud.com/api-oce/api_order_00001.html)"。
- 如果您需要退订该包周期资源，请参考“[退订包周期资源](https://support.huaweicloud.com/api-oce/zh-cn_topic_0082522030.html)”。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v2.1/{{project_id}}/cloudvolumes/{{volume_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    云硬盘ID。
  --os-extend.new_size
    required    integer    body    扩容后的云硬盘大小，单位为GB。扩容的大小必须大于原有云硬盘容量且小于云硬盘最大容量。
    云硬盘最大容量：
    * 数据盘：32768GB
    * 系统盘：1024GB
  --bssParam.cloudServiceConsoleURL
    optional    string    body    订购订单支付完成后，客户可以通过此URL跳转到云服务Console页面查看信息。
  --bssParam.isAutoPay
    optional    string    body    功能说明：是否立即支付。该参数只有在云硬盘为包周期的情况下有意义。默认值为false
    取值范围：
    * true：立即支付，从帐户余额中自动扣费
    * false：不立即支付，创建订单暂不支付
```

## 请求示例

1. 执行 `hcloud EVS ResizeVolume --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS ResizeVolume --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bssParam": {
      "cloudServiceConsoleURL": "value",
      "isAutoPay": "value"
    },
    "os-extend": {
      "new_size": 1
    }
  },
  "path": {
    "project_id": "value",
    "volume_id": "value"
  }
}
```

```bash
hcloud EVS ResizeVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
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
