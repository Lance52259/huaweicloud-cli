# ListAllObjectTypes

获取所有监控对象类型。

  |SLA项|定义|
  |-----|-----|
  |请求成功率|≥99.9%|
  |可用性|Tier 1|
  |数据一致性|最终一致，不一致时长<1 min|
  |吞吐量|80 次/分钟|
  |TP50请求时延|500 ms|
  |TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/performance/v1/mgr-svc/obj-types`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --type
    optional    string    query    字段已废弃，不建议使用。如需使用，请联系华为工程师确认。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListAllObjectTypes --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "en_us": "Network Device",
      "group_en_us": "Network Resource",
      "group_zh_cn": "网络资源",
      "obj_type_id": 281479271677952,
      "parent_obj_type_id": 0,
      "resource_category": "SYS_NetworkDevice",
      "resource_provider": "ict-resource",
      "zh_cn": "网络设备"
    },
    {
      "en_us": "Slot",
      "group_en_us": "Network Resource",
      "group_zh_cn": "网络资源",
      "obj_type_id": 281492156579840,
      "parent_obj_type_id": 281479271677952,
      "resource_category": "SYS_NetworkDeviceBoard",
      "resource_provider": "ict-resource",
      "zh_cn": "单板"
    },
    {
      "en_us": "Interface",
      "group_en_us": "Network Resource",
      "group_zh_cn": "网络资源",
      "obj_type_id": 281483566645248,
      "parent_obj_type_id": 281479271677952,
      "resource_category": "SYS_NetworkDevicePort",
      "resource_provider": "ict-resource",
      "zh_cn": "接口"
    }
  ],
  "error_code": 0,
  "error_msg": "Successful.",
  "status_code": 200
}
```

## 常见错误码

该云服务暂无内置错误码数据。
