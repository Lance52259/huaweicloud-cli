# ListModels

查询AI应用列表，可以根据不同的检索参数进行查询。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/models`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    optional    string    query    描述信息，可支持模糊匹配。
  --exact_match
    optional    string    query    是否对下划线进行转义处理，当模型名称包含下划线时，需要将该参数值设置为true，确保能够正常执行查询操作。默认不填该值。
  --limit
    optional    integer    query    指定每一页返回的最大条目数，默认为“1000”。
  --model_name
    optional    string    query    模型名称，可支持模糊匹配。当模型名称包含下划线时，由于下划线涉及转义处理，因此需要在请求中增加exact_match参数，且参数值设置为true，确保能够正常执行查询操作。
  --model_status
    optional    string    query    模型状态，可根据模型状态执行查询。模型状态：
    - publishing：发布中
    - published：已发布
    - failed：发布失败
    - building： 构建镜像中
    - building_failed： 构建失败
  --model_type
    optional    string    query    模型类型，查询属于该类型的模型列表。model_type与not_model_type为互斥关系，不能同时存在。可选值为TensorFlow、PyTorch、MindSpore、Image、Custom、Template。
  --model_version
    optional    string    query    模型版本。格式需为“数值：数值：数值”，其中数值为1-2位正整数，注意：版本不可以出现例如01.01.01等以0开头的版本号形式。
  --not_model_type
    optional    string    query    模型类型，查询不属于该类型的模型列表。可选值为TensorFlow、PyTorch、MindSpore、Image、Custom、Template。
  --offset
    optional    integer    query    指定要查询页的索引，默认为“0”。
  --order
    optional    string    query    排序方式，枚举值如下：
    - asc: 递增排序
    - desc: 递减排序，默认值
  --sort_by
    optional    string    query    指定排序字段，枚举值如下：
    - create_at：默认值，AI应用创建时间
    - model_version：AI应用版本
    - model_size：AI应用大小
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. 执行 `hcloud ModelArts ListModels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListModels --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": "value",
    "exact_match": "value",
    "limit": 1,
    "model_name": "value",
    "model_status": "value",
    "model_type": "value",
    "model_version": "value",
    "not_model_type": "value",
    "offset": 1,
    "order": "value",
    "sort_by": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ListModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  models.[N].owner
    string    模型所属租户的用户id。
  models.[N].model_version
    string    模型版本。
  models.[N].model_type
    string    模型类型。
  models.[N].description
    string    模型描述信息。
  models.[N].project
    string    模型所属租户的项目id。
  models.[N].source_type
    string    模型来源的类型，仅当模型为自动学习部署过来时有值，取值为auto。
  models.[N].model_id
    string    模型id。
  models.[N].model_source
    string    模型来源。auto：自动学习；algos：预置算法；custom：自定义。
  models.[N].install_type.[N]
    array<string>    模型支持的部署类型列表。
  models.[N].model_size
    integer    模型大小，单位为字节数。
  models.[N].workspace_id
    string    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
  models.[N].model_status
    string    模型状态。
  models.[N].market_flag
    boolean    标识模型是否来自市场。
  models.[N].tunable
    boolean    标识模型是否支持二次调优。true表示支持，false表示不支持。
  models.[N].model_name
    string    模型名称。
  models.[N].create_at
    integer    模型创建时间，距“1970.1.1 0:0:0 UTC”毫秒数。
  models.[N].publishable_flag
    boolean    标识模型是否可发布至市场。
  models.[N].source_copy
    string    镜像复制开关，仅当“model_type”为“Image”时有效。
    
    - true：表示复制镜像模式，无法极速创建AI应用，SWR源目录中的镜像更改或删除不影响服务部署。
    - false：表示不复制镜像模式，可极速创建AI应用，更改或删除SWR源目录中的镜像会影响服务部署。
    不设置值时，默认为复制镜像模式。
  models.[N].tenant
    string    模型所属租户的账号id。
  models.[N].subscription_id
    string    模型订阅ID。
  models.[N].extra
    string    扩展字段。
  models.[N].specification.min_cpu
    string    最小CPU规格。
  models.[N].specification.min_gpu
    string    最小GPU规格。
  models.[N].specification.min_memory
    string    最小内存。
  models.[N].specification.min_ascend
    string    最小Ascend规格。
  total_count
    integer    不分页的情况下符合查询条件的总模型数量。
  count
    integer    符合查询条件的模型数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "models": [
    {
      "create_at": 1533041553000,
      "description": "mnist model",
      "model_id": "10eb0091-887f-4839-9929-cbc884f1e20e",
      "model_name": "mnist",
      "model_size": 5012312,
      "model_type": "tensorflow",
      "model_version": "1.0.0",
      "owner": "6d28e85aa78b4e1a9b4bd83501bcd4a1",
      "project": "d04c10db1f264cfeb1966deff1a3527c",
      "specification": {},
      "tenant": "6d28e85aa78b4e1a9b4bd83501bcd4a1",
      "workspace_id": "0"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
