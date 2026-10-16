# UnsubscribePostpaidVolume

退订包周期计费模式的云硬盘，有如下约束：
-  系统盘、启动盘不可使用当前接口退订，必须和弹性云服务器一起退订
-  接口的请求body体最多可以传60个云硬盘id

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cloudvolumes/unsubscribe`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_ids.[N]
    required    array<string>    body    退订包周期云硬盘的结果。
```

## 请求示例

1. 执行 `hcloud EVS UnsubscribePostpaidVolume --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS UnsubscribePostpaidVolume --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "volume_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EVS UnsubscribePostpaidVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  [N].results.[N].volume_id
    string    卷id对应的结果
  [N].results.[N].order_id
    string    卷id对应的退订订单id，如果是已到期的云硬盘退订，则不显示此字段。
  [N].results.[N].result
    string    volume_id对应的退订结果，只有SUCCESS 和 FAIL两种结果。
  [N].results.[N].fail_reason
    string    当result为FAIL时，此字段显示具体的失败原因。 result为SUCCESS时，不显示此字段。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "results": [
    {
      "order_id": "CS23021116385NAOR",
      "result": "SUCCESS",
      "volume_id": "8739ca48-1b86-46aa-9059-38623ee1346c"
    },
    {
      "fail_reason": "INTERNAL ERROR, please contact customer service",
      "result": "FAIL",
      "volume_id": "fc7d594d-e78f-49a8-ab6e-90ee6b560cb0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
