# ListMetricDatas

查询实例列表指标。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/metric-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --instance_id
    optional    string    query    **参数解释**:
    实例名称。
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --limit
    optional    integer    query    **参数解释**:
    查询记录数。例如该参数设定为10，则查询结果最多只显示10条记录。
    **约束限制**:
    不涉及。
    **取值范围**:
    [1, 50]
    **默认取值**:
    默认为50。
  --name
    optional    string    query    **参数解释**:
    实例名称。
    用于表示实例的名称，同一租户下，同类型的实例名可重名。
    **约束限制**:
    不涉及。
    **取值范围**:
    4~64个字符之间，必须以字母开头，区分大小写，可以包含字母、数字、中划线或者下划线，不能包含其他的特殊字符。
    **默认取值**:
    不涉及。
  --offset
    optional    integer    query    **参数解释**:
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。例如：该参数指定为1，limit指定为10，则只展示第2~11条数据。
    **约束限制**:
    不涉及。
    **取值范围**:
    [0, 2^31-1]
    **默认取值**:
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListMetricDatas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListMetricDatas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListMetricDatas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    **参数解释**：
    实例ID。
    **取值范围**：
    不涉及。
  instances.[N].name
    string    **参数解释**：
    实例名称。
    **取值范围**：
    不涉及。
  instances.[N].status
    string    **参数解释**：
    实例状态。
    **取值范围**：
    - creating，表示实例正在创建。
    - normal，表示实例正常。
    - abnormal，表示实例异常。
    - createfail，表示实例创建失败。
  instances.[N].mode
    string    **参数解释**：
    实例类型。
    **取值范围**：
    不涉及。
  instances.[N].engine_name
    string    **参数解释**：
    引擎名称。
    **取值范围**：
    不涉及。
  instances.[N].engine_version
    string    **参数解释**：
    引擎版本。
    **取值范围**：
    不涉及。
  instances.[N].solution
    string    **参数解释**：
    部署形态。
    **取值范围**：
    不涉及。
  instances.[N].disk_used_size
    string    **参数解释**：
    实例数据磁盘已使用大小。
    **取值范围**：
    不涉及。
  instances.[N].disk_total_size
    string    **参数解释**：
    实例数据磁盘总大小。
    **取值范围**：
    不涉及。
  instances.[N].disk_usage
    string    **参数解释**：
    实例数据磁盘已使用百分比。
    **取值范围**：
    不涉及。
  instances.[N].p80
    string    **参数解释**：
    80% SQL的响应时间。
    **取值范围**：
    不涉及。
  instances.[N].p95
    string    **参数解释**：
    95% SQL的响应时间。
    **取值范围**：
    不涉及。
  instances.[N].deadlocks
    string    **参数解释**：
    死锁次数。
    **取值范围**：
    不涉及。
  instances.[N].buffer_hit_ratio
    string    **参数解释**：
    buffer 命中率。
    **取值范围**：
    不涉及。
  instances.[N].nodes.[N].id
    string    **参数解释**：
    节点ID。
    **取值范围**：
    不涉及。
  instances.[N].nodes.[N].name
    string    **参数解释**：
    节点名称。
    **取值范围**：
    不涉及。
  instances.[N].nodes.[N].role
    string    **参数解释**：
    节点角色。
    **取值范围**：
    - master：主节点。
    - slave：备节点。
    - secondary：日志节点。
    - readreplica：只读节点。
  instances.[N].nodes.[N].component_ids.[N]
    array<string>    **参数解释**：
    组件ID列表。
  total_count
    integer    **参数解释**:
    总记录数。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "buffer_hit_ratio": 0,
      "deadlocks": 0,
      "disk_total_size": 160,
      "disk_usage": 0.62,
      "disk_used_size": 1.05,
      "engine_name": "GaussDB",
      "engine_version": "8.0.92",
      "id": "ad8cd1440aa94a02ae4580fcbebb3143in14",
      "mode": "Ha",
      "name": "user1-v3-independent",
      "nodes": [
        {
          "component_ids": [
            "dn_6001",
            "dn_6002"
          ],
          "id": "6b7616dfb1c14721b1a11dd5654c1515no14",
          "name": "DataNode1",
          "role": "master"
        }
      ],
      "p80": 342,
      "p95": 501,
      "solution": "1主2备",
      "status": "BUILD"
    }
  ],
  "total_count": 100
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
