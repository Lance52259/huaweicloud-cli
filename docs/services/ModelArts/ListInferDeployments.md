# ListInferDeployments

支持分页和筛选，适用于用户在管理控制台或通过API需要查看特定条件下（如服务状态、名称等）的部署列表的情况。调用此接口前，用户必须具有查询部署列表的权限，并提供合法的分页参数（如页码、每页条数）和筛选条件（如部署状态、名称等）。调用成功后，系统将返回符合筛选条件的部署列表，包含指定页码的数据，并返回总页数和总记录数。如果用户没有查询部署列表的权限，或提供的分页参数和筛选条件不合法，调用将返回相应的错误信息。如果系统在查询过程中遇到内部错误，也将返回错误信息并记录日志。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/services/{{service_id}}/deployments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    **参数解释：** 服务ID，在[创建服务](CreateInferService.xml)时即可在返回体中获取，也可通过[查询服务列表](ListInferServices.xml)获取当前用户拥有的服务，其中service_id字段即为服务ID。 **约束限制：** 不涉及。 **取值范围：** 服务ID。 **默认取值：** 不涉及。
  --delete_after
    optional    integer    query    **参数解释：**
    表示查询包含指定天数内已删除的部署，与status同时使用，仅当status取值为all时生效。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    7
  --limit
    optional    integer    query    **参数解释：**
    指定返回的最大条目数。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1,500]
    **默认取值：**
    10。
  --offset
    optional    integer    query    **参数解释：**
    分页列表查询的偏移量。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    0。
  --sort_dir
    optional    string    query    **参数解释：**
    排序方式
    **约束限制：**
    不涉及。
    **取值范围：**
    - ASC: 递增排序。
    - DESC: 递减排序。
    **默认取值：**
    DESC。
  --sort_key
    optional    string    query    **参数解释：**
    排序字段，多个字段以","分隔，支持create_at, update_at，默认值update_at。
    **约束限制：**
    不涉及。
    **取值范围：**
    - create_at：按创建时间排序。
    - update_at：按更新时间排序。
    **默认取值：**
    update_at。
  --status
    optional    string    query    **参数解释：**
    当取值为all时查询包含指定天数内已删除的部署，与delete_after同时使用；当取值为空或非all时进查询未删除的部署。
    **约束限制：**
    不涉及。
    **取值范围：**
    - all：查询包含已删除。
    **默认取值：**
    空。
```

## 请求示例

1. 执行 `hcloud ModelArts ListInferDeployments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListInferDeployments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "service_id": "value"
  },
  "query": {
    "delete_after": 1,
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

```bash
hcloud ModelArts ListInferDeployments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    **参数解释：**
    服务ID，在[创建服务](CreateInferService.xml)时即可在返回体中获取，也可通过[查询服务列表](ListInferServices.xml)获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **取值范围：**
    服务ID。
  data.[N].name
    string    **参数解释：**
    部署名，用户在[创建服务](CreateInferService.xml)时自定义。
    **取值范围：**
    支持1-128个字符，可以包含字母、汉字、数字、连字符和下划线。
  data.[N].infer_name
    string    **参数解释：**
    部署ID。
    **取值范围：**
    不涉及
  data.[N].service_group_name
    string    **参数解释：**
    服务实例组id。
    **取值范围：**
    不涉及
  data.[N].status
    string    **参数解释：**
    服务当前状态，一次只支持一种状态筛选。默认不过滤。
    **取值范围：**
    - DEPLOYING：部署中。
    - FAILED：失败。
    - STOPPED：停止。
    - RUNNING：运行中。
    - DELETING：删除中。
    - STOPPING：停止中。
    - CONCERNING：告警。
    - DELETED：已删除。
    - RESTARTING：重启中。
    - UPGRADING：升级中。
    - ERROR：异常。
    - INTERRUPTING：中断中。
  data.[N].lts_state
    string    **参数解释：**
    部署对接lts状态。
    **取值范围：**
    - ON：开启。
    - OFF：关闭。
  data.[N].mirror_traffic_enable
    boolean    **参数解释：**
    是否开启镜像流量。
    **取值范围：**
    不涉及
  data.[N].mirror_traffic_weight
    string    **参数解释：**
    镜像流量权重。
    **取值范围：**
    50。
  data.[N].weight
    integer    **参数解释：**
    权重百分比，分配到此模型的流量权重，仅当模型部署为在线服务时需要配置。
    **取值范围：**
    [0, 100]。
  data.[N].traffic_ratio
    string    **参数解释：**
    流量比例，单个部署实例预期接收用户的流量与总流量比值，是由流量权重配置和部署状态计算所得的值。
    **取值范围：**
    0.00%~100.00%。
  data.[N].pool_id
    string    **参数解释：**
    专属资源池ID。
    **取值范围：**
    50。
  data.[N].version
    string    **参数解释：**
    服务版本号，以数字及点号组成，形如1.0.1。
    **取值范围：**
    版本长度不超过8位。
  data.[N].deploy_type
    string    **参数解释：**
    部署类型。
    **取值范围：**
    - SINGLE：单机单卡。
    - MULTI：多机多卡。
    - DIST：分布式部署。
  data.[N].create_at
    integer    **参数解释：**
    创建时间，根据创建时的当前时间自动生成。
    **取值范围：**
    毫秒级时间戳，13位数字
  data.[N].update_at
    integer    **参数解释：**
    更新时间，根据更新时的当前时间自动生成。
    **取值范围：**
    毫秒级时间戳，13位数字。
  data.[N].frozen_infos.[N].scene
    string    冻结场景。可选值如下：
    - ARREAR：欠费冻结
    - POLICE：公安冻结
    - ILLEGAL：违规冻结
  data.[N].frozen_infos.[N].effect
    integer    冻结后的影响。可选值如下：
    - 1：冻结后可释放
    - 2：冻结后不可释放
  current
    integer    **参数解释：**
    当前页码，从0开始计数。
    **取值范围：**
    不涉及。
  size
    integer    **参数解释：**
    当前页数量。
    **取值范围：**
    不涉及。
  pages
    integer    **参数解释：**
    总页数，根据传入的limit字段和数据总条数计算得出。如总记录条数为10，limit（单页最大条目数）为3，则页数为4。
    **取值范围：**
    不涉及。
  total
    integer    **参数解释：**
    总记录条数。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 0,
  "data": [
    {
      "create_at": 1747990876171,
      "deploy_type": "SINGLE",
      "id": "841e8dc2-2640-4916-ad21-a18b147b9149",
      "name": "service-ad4f",
      "status": "STOPPED",
      "update_at": 1747994527244,
      "version": "0.0.0"
    }
  ],
  "pages": 1,
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
