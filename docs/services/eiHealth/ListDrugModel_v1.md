# ListDrugModel

获取模型列表

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/drug-models`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --base_model_list
    optional    array<string>    query    基模型id列表
  --create_end_time
    optional    integer    query    最大创建时间
  --create_start_time
    optional    integer    query    最小创建时间
  --creator_list
    optional    array<string>    query    创建者列表
  --finish_end_time
    optional    integer    query    最大结束时间
  --finish_start_time
    optional    integer    query    最小结束时间
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]
  --search_key
    optional    string    query    模糊搜索值
  --sort_dir
    optional    string    query    排序规则 目前默认时间降序
  --sort_key
    optional    string    query    排序规则 目前默认时间降序，支持根据create_time|finish_time|base_model_name
  --status_list
    optional    array<string>    query    模型状态列表
  --type_list
    optional    array<string>    query    模型类型列表
```

## 请求示例

1. 执行 `hcloud eiHealth ListDrugModel/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListDrugModel/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "base_model_list": [
      "value1"
    ],
    "create_end_time": 1,
    "create_start_time": 1,
    "creator_list": [
      "value1"
    ],
    "finish_end_time": 1,
    "finish_start_time": 1,
    "limit": 1,
    "offset": 1,
    "search_key": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status_list": [
      "value1"
    ],
    "type_list": [
      "value1"
    ]
  }
}
```

```bash
hcloud eiHealth ListDrugModel/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  models.[N].name
    string    模型名称
  models.[N].id
    string    模型ID
  models.[N].type
    string    模型类型
  models.[N].create_time
    string    模型创建时间
  models.[N].finish_time
    string    模型结束时间
  models.[N].creator
    string    创建模型的用户名称
  models.[N].status
    string    作业状态
  models.[N].shareable
    boolean    是否打开组织共享
  models.[N].data_quantity
    integer    模型数据量
  models.[N].file.source
    string    模型数据文件来源
  models.[N].file.url
    string    文件URL，用户私有数据中心为项目路径、公共数据场景为obs地址
  models.[N].file.eihealth_project_id
    string    模型文件所在项目id，仅文件为数据中心时填写
  models.[N].value_range.lower
    number    值域下限
  models.[N].value_range.upper
    number    值域上限
  models.[N].description
    string    模型描述信息
  models.[N].failed_message
    string    失败提示，当作业执行失败时会返回
  models.[N].losses.[N]
    array<number>    模型训练loss信息
  models.[N].metrics.[N].name
    string    评估指标的名称
  models.[N].metrics.[N].value
    number    评估指标的评估结果
  models.[N].base_model_id
    string    基模型id
  models.[N].base_model_name
    string    基模型名称
  count
    integer    模型总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "models": [
    {
      "base_model_id": "pangu-drug-model",
      "base_model_name": "pangu-drug-model",
      "create_time": "2021-01-30T02:34:36Z",
      "creator": "demo-user",
      "data_quantity": 1000,
      "description": "description",
      "file": {
        "source": "PRIVATE",
        "url": "project:/file/data.csv"
      },
      "finish_time": "2021-01-30T02:53:26Z",
      "id": "56e0f1b0-ac10-46a5-8fa7-b26831d7d488",
      "losses": [
        6.2,
        1.2,
        4.54
      ],
      "metrics": [
        {
          "name": "rmse",
          "value": 0.3744
        },
        {
          "name": "mae",
          "value": 0.2844
        },
        {
          "name": "pcc",
          "value": 0.4871
        }
      ],
      "name": "demo_name",
      "shareable": true,
      "status": "FINISHED",
      "type": "binary"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
