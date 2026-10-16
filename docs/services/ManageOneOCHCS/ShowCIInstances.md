# ShowCIInstances

查询指定CI实例数据。

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|30 次/分钟|
|TP50请求时延|1000 ms|
|TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/tenant-resource/v1/instances/{{class-name}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --condition
    optional    string    header    查询条件，受HttpHeader最大16384字符限制。条件示例：[{"simple":{"name":"regionId","value":"C4CA4238A0B933828DCC509A6F75849B","operator":"equal"}},{"logOp":"and","simple":{"caseSensitive":false,"name":"name","value":"NGINX-0","operator":"equal"}}]。字段说明：Condition(关键字)，Simple(关键字)，logOp(条件连接符,可取的值有"and","or")，name(资源的属性名称)，value(属性值)，operator(运算符，可取的值有"equal","not equal","contain","not contain","in","not in","is null","not null"等)。条件说明：{"simple":{"name":"regionId","value":"C4CA4238A0B933828DCC509A6F75849B","operator":"equal"}}表示regionId="C4CA4238A0B933828DCC509A6F75849B"。{"logOp":"and","simple":{"caseSensitive":false,"name":"name","value":"NGINX-0","operator":"equal"}}表示name="NGINX-0",加上"caseSensitive":false则表示属性值"NGINX-0"不区分大小写，"logOp":"and"表示这个查询条件与上一个条件是and关系。。
  --contentSelector
    optional    string    header    要返回的字段，默认返回所有字段，格式：["attr1","attr2"]。
  --count
    optional    boolean    header    -
  --orderBy
    optional    string    header    排序方式，格式：[{"field":"attr1","asc":true}]。分页查询时，建议填写该参数明确排序字段和排序方式，确保返回数据顺序的唯一性，否则无法确保返回数据顺序唯一性。
  --pageNo
    optional    integer    header    页码，默认值1。如果小于1，使用默认值。
  --pageSize
    optional    integer    header    页大小，默认值20。如果小于1，使用默认值。
  --class-name
    required    string    path    资源类型，和《资源北向模型》中的资源类型保持一致。
  --cloudId
    optional    string    query    资源的cloudId
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowCIInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowCIInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "class-name": "value"
  },
  "query": {
    "cloudId": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ShowCIInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currentPage": 1,
  "objList": [
    {
      "arch": "",
      "bizRegionId": "",
      "bizRegionName": "",
      "class_Id": 1045,
      "class_Name": "CLOUD_IMAGE",
      "createdAt": "2017-04-17T08:04:50Z",
      "id": 582467356328447200,
      "imageSize": "18",
      "last_Modified": 1492420491805,
      "minDisk": "0",
      "minRam": "0",
      "name": "testCreateImageByECS_kvm",
      "nativeId": "ac28c940-eb87-43d0-82fa-7f8e1a0ffd92",
      "osType": "Linux",
      "osVersion": "Ubuntu 10.04 64bit",
      "ownerId": 5924528924539079000,
      "projectId": "9f36d1f0dfc247aa925ec1b35856ff8f",
      "regionId": 1,
      "regionName": "Global",
      "resId": 5249518643927268000,
      "tenantId": "",
      "tenantName": ""
    }
  ],
  "pageSize": 1,
  "totalNum": 48,
  "totalPageNo": 48
}
```

## 常见错误码

该云服务暂无内置错误码数据。
