# CountCSMCIRelationInstances

查询符合条件的某类型关系的实例数量。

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
- 请求方式：`GET /rest/cmdb/v1/instances/relations/{{relationName}}/statistics`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --relationName
    required    string    path    资源关系名称。
  --condition
    optional    string    query    查询条件，受Http Header最大81920字符限制。条件示例：[{"simple":{"name":"source_Instance_Id","value":"C726DF8E2E8446FDA17D6D3B7C495DFF","operator":"equal"}},{"logOp":"and","simple":{"caseSensitive":false,"name":"target_Instance_Id","value":"59DBFB6123593CC585841CAE0A4F4844","operator":"equal"}}]。字段说明：Condition(关键字)，Simple(关键字)，logOp(条件连接符,可取的值有"and","or")，name(资源的属性属性名称)，value(属性值)，operator(运算符，可取的值有"equal","not equal","contain","not contain","in","not in","is null","not null"等)。条件说明：{"simple":{"name":"source_Instance_Id","value":"C726DF8E2E8446FDA17D6D3B7C495DFF","operator":"equal"}}表示source_Instance_Id="C726DF8E2E8446FDA17D6D3B7C495DFF"。{"logOp":"and","simple":{"caseSensitive":false,"name":"target_Instance_Id","value":"59DBFB6123593CC585841CAE0A4F4844","operator":"equal"}}表示target_Instance_Id="59DBFB6123593CC585841CAE0A4F4844",加上"caseSensitive":false则表示属性值不区分大小写，"logOp":"and"表示这个查询条件与上一个条件是and关系。
```

## 请求示例

```bash
hcloud ManageOneOCHCS CountCSMCIRelationInstances --cli-profile=profileName --relationName=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 895
}
```

## 常见错误码

该云服务暂无内置错误码数据。
