# ShowStarrocksParams

按节点类型查询参数

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --node_type
    required    string    query    节点类型。取值范围:
    - be
    - fe
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowStarrocksParams --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowStarrocksParams --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "node_type": "value",
    "offset": 1
  }
}
```

```bash
hcloud GaussDB ShowStarrocksParams --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configurations.datastore_version_name
    string    数据库版本名称。
  configurations.datastore_name
    string    数据库名称。
  configurations.configuration_id
    string    **参数解释**：
    
    参数组ID。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为pr07，长度为36个字符。
  configurations.created
    string    创建时间，格式为"yyyy-mm-ddThh:mm:ssZ"。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  configurations.updated
    string    更新时间，格式为"yyyy-mm-ddThh:mm:ssZ"。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  total_count
    integer    参数信息的总数。
  parameter_values.[N].name
    string    参数名称。
  parameter_values.[N].value
    string    参数值。
  parameter_values.[N].restart_required
    boolean    是否需要重启。
    - false：否。
    - true：是。
  parameter_values.[N].readonly
    boolean    是否只读。
    - false：否。
    - true：是。
  parameter_values.[N].value_range
    string    参数值范围，如Integer取值0-1、Boolean取值true|false等。
  parameter_values.[N].type
    string    参数类型,可取取值如下：
    - string
    - integer
    - boolean 
    - list 
    - float
  parameter_values.[N].description
    string    参数描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"configurations\": {\n        \"datastore_name\": \"taurus\",\n        \"datastore_version_name\": \"2.0\",\n        \"created\": \"2024-05-17T02:58:32+0000\",\n        \"updated\": \"2024-05-17T08:51:45+0000\"\n    },\n    \"parameter_values\": [\n        {\n            \"name\": \"auto_increment_increment\",\n            \"value\": \"1\",\n            \"restart_required\": false,\n            \"readonly\": false,\n            \"value_range\": \"1-65535\",\n            \"type\": \"integer\",\n            \"description\": \"auto_increment_increment和auto_increment_offset 用于master-to-master的复制，并可以用来控制AUTO_INCREMENT列的操作。\"\n        },\n    ],\n    \"total_count\": 140\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
