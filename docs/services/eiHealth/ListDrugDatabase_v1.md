# ListDrugDatabase

获取数据库列表

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/drug/databases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]
  --search_key
    optional    string    query    数据库名称搜索
  --sort_dir
    optional    string    query    排序规则 目前默认时间降序
  --sort_key
    optional    string    query    排序规则 目前默认时间降序，支持根据create_time|update_time
  --type
    optional    string    query    数据库类型搜索
```

## 请求示例

1. 执行 `hcloud eiHealth ListDrugDatabase/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListDrugDatabase/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "search_key": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "type": "value"
  }
}
```

```bash
hcloud eiHealth ListDrugDatabase/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  databases.[N].id
    string    数据库id
  databases.[N].name
    string    数据库名称
  databases.[N].type
    string    数据库类型
  databases.[N].status
    string    数据库状态
  databases.[N].description
    string    数据库描述
  databases.[N].create_time
    string    数据库创建时间
  databases.[N].update_time
    string    数据库更新时间
  databases.[N].creator
    string    创建数据库的用户名称
  databases.[N].failed_message
    string    失败提示，当作业执行失败时会返回
  databases.[N].css_id
    string    css集群id
  databases.[N].css_name
    string    css集群名称
  databases.[N].files.[N].source
    string    数据库文件来源
  databases.[N].files.[N].url
    string    文件URL，用户私有数据中心为项目路径、公共数据场景为obs地址
  databases.[N].files.[N].eihealth_project_id
    string    数据库文件所在项目id，仅文件为数据中心时填写
  databases.[N].files.[N].status
    string    数据库文件写入状态
  databases.[N].files.[N].failed_reason
    string    失败原因
  databases.[N].columns.[N]
    array<string>    数据库列名
  databases.[N].shareable
    boolean    是否打开组织共享
  databases.[N].data_num
    integer    分子数量
  count
    integer    数据库总数
  cur_user_count
    integer    当前用户数据库总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
1
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
