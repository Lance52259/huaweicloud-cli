# ShowCIInstanceTableAttrs

查询单个资源实例指定表格属性值列表。

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10tps|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/cmdb/v1/instances/{{className}}/{{instanceId}}/{{tableAttrName}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --className
    required    string    path    资源类型名称。
  --instanceId
    required    string    path    资源实例ID。
  --tableAttrName
    required    string    path    表格属性名称,type为table的属性名。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowCIInstanceTableAttrs --cli-profile=profileName --className=value --instanceId=value --tableAttrName=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "objList": [
    {
      "class_Id": 1058,
      "class_Name": "SYS_Disk",
      "confirmStatus": "unconfirmed",
      "id": "0A8615587A8137CAA9CB3464445CCE07",
      "last_Modified": 1539244978927,
      "name": "disk-3",
      "physicalType": "unknown",
      "resId": "0A8615587A8137CAA9CB3464445CCE07",
      "serverId": "40E2B2A5708A3F078D55EF405483DC58",
      "status": "unknown"
    },
    {
      "class_Id": 1058,
      "class_Name": "SYS_Disk",
      "confirmStatus": "unconfirmed",
      "id": "79C00C6C58E432029320A628B7317872",
      "last_Modified": 1539244978927,
      "name": "disk-1",
      "physicalType": "unknown",
      "resId": "79C00C6C58E432029320A628B7317872",
      "serverId": "40E2B2A5708A3F078D55EF405483DC58",
      "status": "unknown"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
