# ShowActiveAlarmCsns

当前告警初始查询，获取告警流水号列表。

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.95%|
|可用性|Tier3|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量（tiny2）|1tps|
|吞吐量（small）|1tps|
|吞吐量（medium）|1tps|
|吞吐量（large）|1tps|
|TP50请求时延|10000ms|
|TP99.9请求时延|20000ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/fault/v1/current-alarms/csns`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dataType
    optional    string    body    该参数只对“/fmdata/v1/alarms”的post方法必要，可取值为：current-当前告警查询，history-历史告警查询，shielded-屏蔽告警查询，event-事件查询
  --query.expression
    optional    string    body    由"and"、"or"、"not"、括号和QFilterElement的name组成的条件逻辑表达式。目前只支持"and"关系；没有该tag时默认所有条件元素为"and"关系
  --query.filters.[N].field
    optional    string    body    条件对应的字段名称，当前支持的字段有：
  --query.filters.[N].name
    optional    string    body    条件名称，唯一标识一个过滤条件
  --query.filters.[N].operator
    optional    string    body    条件操作符，当前支持的操作符有："="等于，"<"小于，"<="小于等于，">"大于，">="大于等于，"!="不等于，"in"属于集合，"like"包含字符串，"between"介于两个数字之间
  --query.filters.[N].values.[N]
    optional    array<string>    body    条件取值
  --size
    optional    integer    body    返回的结果集最大条数，按设置的排序条件，返回最前的N条记录。无此条件或者不是正整数时，表示查询全部。结果集最大不超过2万条。
  --sort.[N].field
    optional    string    body    排序字段
  --sort.[N].order
    optional    string    body    升降序，“ASC”升序，“DESC”降序
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowActiveAlarmCsns --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowActiveAlarmCsns --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dataType": "value",
    "query": {
      "expression": "value",
      "filters": [
        {
          "field": "value",
          "name": "value",
          "operator": "value",
          "values": [
            {}
          ]
        }
      ]
    },
    "size": 1,
    "sort": [
      {
        "field": "value",
        "order": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneOCHCS ShowActiveAlarmCsns --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "csns": [
    80583601,
    80583507,
    80583485,
    80583467,
    80583445,
    80582758,
    80575462,
    80574107,
    80560211,
    80539685
  ],
  "sizeExceeded": true
}
```

## 常见错误码

该云服务暂无内置错误码数据。
