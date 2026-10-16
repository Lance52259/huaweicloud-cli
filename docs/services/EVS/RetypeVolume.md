# RetypeVolume

对按需或者包周期云硬盘进行磁盘类型变更。
[在磁盘类型变更包周期云硬盘的场景下：](tag:hws)
- [如果您需要查看订单可用的优惠券，请参考"[查询订单可用优惠券](https://support.huaweicloud.com/api-oce/zh-cn_topic_0092953630.html)"。](tag:hws)
- [如果您需要支付订单，请参考"[支付包周期产品订单](https://support.huaweicloud.com/api-oce/api_order_00030.html)"。](tag:hws)
- [如果您需要查询订单的资源开通详情，请参考"[查询订单的资源开通详情](https://support.huaweicloud.com/api-oce/api_order_00001.html)"。](tag:hws)
- [如果您需要退订该包周期资源，请参考“[退订包周期资源](https://support.huaweicloud.com/api-oce/zh-cn_topic_0082522030.html)”。](tag:hws)

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/volumes/{{volume_id}}/retype`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    磁盘ID。
  --os-retype.new_type
    required    string    body    变更至指定的云硬盘类型
  --bssParam.cloudServiceConsoleURL
    optional    string    body    订购订单支付完成后，客户可以通过此URL跳转到云服务Console页面查看信息。
  --bssParam.isAutoPay
    optional    string    body    功能说明：是否立即支付。该参数只有在云硬盘为包周期的情况下有意义。默认值为false
    取值范围：
    * true：立即支付，从帐户余额中自动扣费
    * false：不立即支付，创建订单暂不支付
  --os-retype.architecture_type
    optional    string    body    取值为arm或x86，表示磁盘变配到指定架构的存储池
  --os-retype.iops
    optional    integer    body    云硬盘iops大小。
  --os-retype.metadata.{*}
    optional    string    body    元数据。
  --os-retype.throughput
    optional    integer    body    云硬盘的吞吐量大小。
```

## 请求示例

1. 执行 `hcloud EVS RetypeVolume --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS RetypeVolume --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bssParam": {
      "cloudServiceConsoleURL": "value",
      "isAutoPay": "value"
    },
    "os-retype": {
      "architecture_type": "value",
      "iops": 1,
      "metadata": {
        "{*}": "value"
      },
      "new_type": "value",
      "throughput": 1
    }
  },
  "path": {
    "project_id": "value",
    "volume_id": "value"
  }
}
```

```bash
hcloud EVS RetypeVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "4011af9965d85d3c0165d8628c650007"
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
