# DeleteCIInstanceTableAttrs

批量删除资源实例表格属性值,单次最多删除20条资源实例数据。

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10 tps|
|TP50请求时延|1000 ms|
|TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/cmdb/v1/instances/{{className}}/{{instanceId}}/{{tableAttrName}}/{{pathId}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --className
    required    string    path    资源类型名称
  --instanceId
    required    string    path    资源实例ID
  --pathId.[N]
    required    array<string>    path    资源实例的表格属性资源ID
  --tableAttrName
    required    string    path    表格属性名称
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS DeleteCIInstanceTableAttrs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS DeleteCIInstanceTableAttrs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "className": "value",
    "instanceId": "value",
    "pathId.[N]": [
      "value1"
    ],
    "tableAttrName": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS DeleteCIInstanceTableAttrs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
