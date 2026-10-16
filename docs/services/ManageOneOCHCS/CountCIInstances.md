# CountCIInstances

查询指定CI类型的实例数量。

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
- 请求方式：`GET /rest/tenant-resource/v1/instances/{{class-name}}/statistics`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --class-name
    required    string    path    资源类型，和《资源北向模型》中的资源类型保持一致。
  --condition
    optional    string    query    查询条件，受HttpHeader最大81920字符限制。条件示例：[{"simple":{"name":"regionId","value":"C4CA4238A0B933828DCC509A6F75849B","operator":"equal"}},{"logOp":"and","simple":{"caseSensitive":false,"name":"name","value":"NGINX-0","operator":"equal"}}]。字段说明：Condition(关键字)，Simple(关键字)，logOp(条件连接符,可取的值有"and","or")，name(资源的属性名称)，value(属性值)，operator(运算符，可取的值有"equal","not equal","contain","not contain","in","not in","is null","not null"等)。条件说明：{"simple":{"name":"regionId","value":"C4CA4238A0B933828DCC509A6F75849B","operator":"equal"}}表示regionId="C4CA4238A0B933828DCC509A6F75849B"。{"logOp":"and","simple":{"caseSensitive":false,"name":"name","value":"NGINX-0","operator":"equal"}}表示name="NGINX-0",加上"caseSensitive":false则表示属性值"NGINX-0"不区分大小写，"logOp":"and"表示这个查询条件与上一个条件是and关系。。
```

## 请求示例

```bash
hcloud ManageOneOCHCS CountCIInstances --cli-profile=profileName --class-name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
