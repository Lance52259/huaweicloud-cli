# DeleteReason

删除告警可能原因与修复建议信息。

|SLA项|定义|
|-----|-----|
|请求成功率| >=99%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量（tiny2）|5tps|
|吞吐量（small）|5tps|
|吞吐量（medium）|5tps|
|吞吐量（large）|5tps|
|TP50请求时延|100ms|
|TP99.9请求时延|1000ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/fault/v1/alarm-reasons/{{alarm-group-id}}/{{alarm-id}}/{{reason-id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --alarm-group-id
    required    string    path    告警分组标识，如果没有则填充来源系统类型（特殊：对接的是设备而不是系统时，该字段对应设备类型标识）。
  --alarm-id
    required    string    path    告警标识。来自driver的告警唯一标识，driver内唯一。
  --reason-id
    required    string    path    原因标识。要求整型字符串（字符串会转Integer类型）。
```

## 请求示例

```bash
hcloud ManageOneOCHCS DeleteReason --cli-profile=profileName --alarm-group-id=value --alarm-id=value --reason-id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resultCode": "success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
