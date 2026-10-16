# UpdatePeriodToOnDemand

功能描述：客户可以设置包年/包月资源到期后转为按需资源计费。包年/包月计费模式到期后，按需的计费模式即生效

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v2/orders/subscriptions/resources/to-on-demand`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --operation
    required    string    body    设置或取消包年/包月资源到期转按需的操作。 SET_UP：设置CANCEL：取消
  --resource_ids.[N]
    required    array<string>    body    资源ID。 您可以调用“查询客户包年/包月资源列表”接口获取资源ID。 此处只支持设置主资源ID，最多可设置100个资源ID。设置后，主资源及其对应的从资源将一起转为按需资源。 请根据“查询客户包年/包月资源列表”接口响应参数中的“is_main_resource”参数来标识资源是否为主资源。
```

## 请求示例

1. 执行 `hcloud BSSINTL UpdatePeriodToOnDemand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL UpdatePeriodToOnDemand --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "operation": "value",
    "resource_ids": [
      {}
    ]
  }
}
```

```bash
hcloud BSSINTL UpdatePeriodToOnDemand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_details.[N].error_code
    string    状态码。
  error_details.[N].error_msg
    string    错误描述信息。
  error_details.[N].id
    string    出现错误的客户ID或批量处理消息的ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_details": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
