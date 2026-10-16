# ListInferServices

支持分页和筛选

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/services`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    optional    string    query    **参数解释：**
    资产ID，查询使用了指定资产的服务，默认不过滤。可通过[资产管理][模型列表]获取。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --auth_type
    optional    string    query    **参数解释：**
    认证类型，默认不过滤。
    **约束限制：**
    不涉及。
    **取值范围：**
    - TOKEN：IAM Token认证。
    - API_KEY：API Key认证。
    - NONE：无认证。
    **默认取值：**
    不涉及。
  --description
    optional    string    query    **参数解释：**
    服务描述，模糊查询，默认不过滤。由用户[创建服务](CreateInferService.xml)时自行填写。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --id
    optional    string    query    **参数解释：**
    服务ID，在[创建服务](CreateInferService.xml)时即可在返回体中获取，也可通过[查询服务列表](ListInferServices.xml)获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    服务ID。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    指定返回的最大条目数。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1,500]
    **默认取值：**
    10。
  --name
    optional    string    query    **参数解释：**
    服务名，用户在[创建服务](CreateInferService.xml)时自定义。
    **约束限制：**
    服务在删除之前名字不能重复。
    **取值范围：**
    支持1-128个字符，可以包含字母、汉字、数字、连字符和下划线。
    **默认取值：**
    不涉及。
  --node_ip
    optional    string    query    **参数解释：**
    节点IP地址，按节点IP地址查询该节点IP下POD对应的服务，默认不过滤。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --offset
    optional    integer    query    **参数解释：**
    分页列表查询的偏移量。
    **约束限制：**
    offset必须是limit的整数倍。
    **取值范围：**
    不涉及。
    **默认取值：**
    0。
  --pool_id
    optional    string    query    **参数解释：**
    资源池ID，查询指定资源池下的服务，默认不过滤。可通过[查询资源池列表](ShowPool.xml)获取。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --pool_name
    optional    string    query    **参数解释：**
    资源池name，查询指定资源池下的服务，默认不过滤。可通过[查询资源池列表](ShowPool.xml)获取。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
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
    服务当前状态，查询指定状态的过滤。默认不过滤。
    **约束限制：**
    不涉及。
    **取值范围：**
    - DEPLOYING：部署中。
    - FAILED：失败。
    - STOPPED：停止。
    - RUNNING：运行中。
    - DELETING：删除中。
    - STOPPING：停止中。
    - CONCERNING：告警。
    - UPGRADING：升级中。
    - ERROR：异常。
    - INTERRUPTING：中断中。
    **默认取值：**
    不涉及。
  --tags
    optional    string    query    **参数解释：**
    标签，查询指定标签的服务，默认不过滤。根据标签过滤service参数，格式：每组tag之间使用英文逗号分隔，每个标签内的key和value使用英文竖划线分隔，例：tag_key1|tag_value1,tag_key2|tag_value2
    **约束限制：**
    不以逗号，竖划线开头，不以逗号结尾，不出现连续的竖划线和逗号，允许中文、西文、葡文等语言以及空格_.:/=+-@特殊字符，且字符间以逗号或者竖划线分隔。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --type
    optional    string    query    **参数解释：**
    推理服务类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - REAL_TIME：在线服务。
    - ASYNC_REAL_TIME：异步服务。
    **默认取值：**
    不涉及。
  --user_name
    optional    string    query    **参数解释：**
    创建者，即创建服务的用户名。
    **约束限制：**
    不涉及。
    **取值范围：**
    创建服务的用户名。
    **默认取值：**
    不涉及。
  --workspace_id
    optional    string    query    **参数解释：**
    工作空间ID。
    **取值范围：**
    - 0：默认空间ID
    - 由数字和小写字母组成的32位字符：其他空间ID，可参考[工作空间创建](CreateWorkspace.xml)
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListInferServices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListInferServices --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_id": "value",
    "auth_type": "value",
    "description": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "node_ip": "value",
    "offset": 1,
    "pool_id": "value",
    "pool_name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "tags": "value",
    "type": "value",
    "user_name": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ListInferServices --cli-profile=profileName --cli-jsonInput=request.json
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
    服务名，用户在[创建服务](CreateInferService.xml)时自定义。
    **取值范围：**
    支持1-128个字符，可以包含字母、汉字、数字、连字符和下划线。
  data.[N].status
    string    **参数解释：**
    服务当前状态。
    **取值范围：**
    - DEPLOYING：部署中。
    - FAILED：失败。
    - STOPPED：停止。
    - RUNNING：运行中。
    - DELETING：删除中。
    - STOPPING：停止中。
    - CONCERNING：告警。
    - UPGRADING：升级中。
    - ERROR：异常。
    - INTERRUPTING：中断中。
  data.[N].version
    string    **参数解释：**
    服务版本号，以数字及点号组成，形如1.0.1。
    **取值范围：**
    1.0.0 ~ 99.99.99，长度不超过8位。
  data.[N].version_count
    integer    **参数解释：**
    服务版本数量。
    **取值范围：**
    不涉及。
  data.[N].description
    string    **参数解释：**
    服务描述，由用户[创建服务](CreateInferService.xml)时自行填写。
    **取值范围：**
    不涉及
  data.[N].type
    string    **参数解释：**
    推理服务类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - REAL_TIME：在线服务。
    - ASYNC_REAL_TIME：异步服务。
    **默认取值：**
    不涉及。
  data.[N].deploy_type
    string    **参数解释：**
    部署类型。
    **取值范围：**
    - SINGLE：单机单卡。
    - MULTI：多机多卡。
  data.[N].user_name
    string    **参数解释：**
    创建服务的用户名。
    **取值范围：**
    用户名。
  data.[N].workspace_id
    string    **参数解释：**
    工作空间ID。
    **取值范围：**
    - 0：默认空间ID。
    - 由数字和小写字母组成的32位字符：其他空间ID，可参考[工作空间创建](CreateWorkspace.xml)。
  data.[N].create_at
    integer    **参数解释：**
    创建时间，根据创建时的当前时间自动生成。
    **取值范围：**
    毫秒级时间戳，13位数字。
  data.[N].update_at
    integer    **参数解释：**
    更新时间，根据更新时的当前时间自动生成。
    **取值范围：**
    毫秒级时间戳，13位数字。
  data.[N].auth_type
    string    **参数解释：**
    在线服务认证类型。
    **取值范围：**
    - TOKEN：IAM Token认证。
    - API_KEY：API Key认证。
    - NONE：无认证。
  data.[N].task_type
    string    **参数解释：**
    模型类型。
    **取值范围：**
    - TEXT_GENERATION：文本生成
    - IMAGE_UNDERSTANDING：图像理解
    - VIDEO_GENERATION：视频生成
    - IMAGE_GENERATION：图像生成
    - RERANK：重排序
    - VECTOR_MODEL：向量模型
    - EMBEDDING：Embedding嵌入
  data.[N].tags.[N].key
    string    **参数解释：**
    标签键字段。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为1~128，标签的键可以包含任意语种字母、数字、空格，以及_ . : = + - @特殊字符，但首尾不能含有空格，不能以_sys_开头。
    **默认取值：**
    不涉及。
  data.[N].tags.[N].value
    string    **参数解释：**
    标签值字段。
    **取值范围：**
    长度为255，包括字母、数字、下划线、点、斜杠、等号、加号、减号和@符号。
  data.[N].schedule.[N].due_time
    integer    **参数解释：**
    触发时间，UTC毫秒，13位时间戳。
    **取值范围：**
    不涉及。
  data.[N].schedule.[N].duration
    integer    **参数解释：**
    对应的时间单位的数值。
    **取值范围：**
    不涉及。
  data.[N].schedule.[N].time_unit
    string    **参数解释：**
    调度时间单位。
    **取值范围：**
    - MINUTES：分钟。
    - HOURS：小时。
    - DAYS：天。
  data.[N].schedule.[N].type
    string    **参数解释：**
    调度类型，当前仅支持取值为STOP。
    **取值范围：**
    - STOP：停止。
  data.[N].schedule.[N].processed
    boolean    **参数解释：**
    表示是否处理完成。
    **取值范围：**
    - true：该定时任务已经执行过。
    - false：该定时任务尚未执行。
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
"{\n  \"current\": 0,\n  \"data\": [\n    {\n      \"id\": \"841e8dc2-2640-4916-ad21-a18b147b9149\",\n      \"name\": \"service_name***example\",\n      \"status\": \"STOPPED\",\n      \"version\": \"0.0.1\",\n      \"version_count\": 1,\n      \"description\": \"infer-description\",\n      \"type\": \"REAL_TIME\",\n      \"deploy_type\": \"SINGLE\",\n      \"user_name\": \"user_name***example\",\n      \"workspace_id\": \"0\",\n      \"create_at\": 1747990876171,\n      \"update_at\": 1747994527244,\n      \"auth_type\": \"API_KEY\",\n      \"task_type\": \"TEXT_GENERATION\",\n       \"tags\": [\n         {\n           \"key\":\"标签key\",\n           \"value\":\"标签value\"\n         }\n       ],\n       \"schedule\": [\n        {\n          \"due_time\": 1749798035000,\n          \"duration\": 3,\n          \"processed\": true,\n          \"time_unit\": \"HOURS\",\n          \"type\": \"STOP\"\n        }\n      ]\n    }\n  ],\n  \"pages\": 1,\n  \"size\": 1,\n  \"total\": 1\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
