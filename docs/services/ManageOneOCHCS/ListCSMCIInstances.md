# ListCSMCIInstances

查询指定资源类型的所有实例。

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10 tps|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/cmdb/v1/instances/{{className}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --className
    required    string    path    资源类型名称。
  --cloudId
    optional    string    query    多云的nativeId。
  --condition
    optional    string    query    查询条件，受Http Header最大81920字符限制。条件示例："constraint":[{"simple":{"name":"incharger","value":"ManageOne","operator":"equal"}},{"logOp":"and","simple":{"caseSensitive":false,"name":"name","value":"B080-Cabinet01","operator":"equal"}}]。字段说明：Condition(关键字)，Constraint(关键字)，Simple(关键字)，logOp(条件连接符,可取的值有"and","or")，name(资源的属性名称)，value(属性值)，operator(运算符，可取的值有"equal","not equal","contain","not contain","in","not in","is null","not null"等)。条件说明：{"simple":{"name":"incharger","value":"ManageOne","operator":"equal"}}表示incharger="ManageOne"。{"logOp":"and","simple":{"caseSensitive":false,"name":"name","value":"B080-Cabinet01","operator":"equal"}}表示name="B080-Cabinet01",加上"caseSensitive":false则表示属性值"B080-Cabinet01"不区分大小写，"logOp":"and"表示这个查询条件与上一个条件是and关系。
  --contentSelector
    optional    string    query    要返回的字段，默认返回所有字段，格式：["attr1","attr2"]。
  --count
    optional    boolean    query    预留字段，暂不支持使用。
  --groupName
    optional    string    query    要返回的属性所属属性组名称，默认不返回属性组属性。预留字段，目前暂不支持按条件查询。
  --orderBy
    optional    string    query    排序方式，格式：[{"field":"attr1","asc":true}]。分页查询时，建议填写该参数明确排序字段和排序方式，确保返回数据顺序的唯一性，否则无法确保返回数据顺序唯一性。
  --pageNo
    optional    integer    query    页码，默认值1。
  --pageSize
    optional    integer    query    页大小，默认值20。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListCSMCIInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListCSMCIInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "className": "value"
  },
  "query": {
    "cloudId": "value",
    "condition": "value",
    "contentSelector": "value",
    "count": true,
    "groupName": "value",
    "orderBy": "value",
    "pageNo": 1,
    "pageSize": 1
  }
}
```

```bash
hcloud ManageOneOCHCS ListCSMCIInstances --cli-profile=profileName --cli-jsonInput=request.json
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
      "class_Id": 1194,
      "class_Name": "SYS_DataCenter",
      "id": "C726DF8E2E8446FDA17D6D3B7C495DFF",
      "last_Modified": 1496321202457,
      "name": "shanghai",
      "remark": "Upload device From IES",
      "resId": "C726DF8E2E8446FDA17D6D3B7C495DFF"
    }
  ],
  "pageSize": 20,
  "totalNum": 1,
  "totalPageNo": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
