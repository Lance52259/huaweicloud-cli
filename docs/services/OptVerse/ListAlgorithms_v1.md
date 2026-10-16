# ListAlgorithms

批量查询设计项目列表

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/llm4ad/algorithms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --create_time_end
    optional    integer    query    **参数解释**：
    创建时间过滤条件，终止过滤时间
    **约束限制**：
    不涉及
    **取值范围**：
    [0,9999999999999]
    **默认取值**：
    无
  --create_time_start
    optional    integer    query    **参数解释**：
    创建时间过滤条件，初始过滤时间
    **约束限制**：
    不涉及
    **取值范围**：
    [0,9999999999999]
    **默认取值**：
    无
  --id
    optional    string    query    **参数解释**：
    算法id
    **约束限制**：
    不涉及
    **取值范围**：
    长度[0,64]
    **默认取值**：
    不涉及
  --lang
    optional    string    query    **参数解释**：
    编程语言，可选python,c++,java
    **约束限制**：
    不涉及
    **取值范围**：
    python,c++,java
    **默认取值**：
    0
  --limit
    optional    integer    query    **参数解释**：
    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]。
    **约束限制**：
    不涉及
    **取值范围**：
    [1,1000]
    **默认取值**：
    100
  --name
    optional    string    query    **参数解释**：
    算法名称
    **约束限制**：
    不涉及
    **取值范围**：
    长度[0,128]
    **默认取值**：
    0
  --offset
    optional    integer    query    **参数解释**：
    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]。
    **约束限制**：
    不涉及
    **取值范围**：
    [0,100000000]
    **默认取值**：
    0
  --order
    optional    string    query    **参数解释**：
    排序规则，目前默认创建时间降序。
    **约束限制**：
    不涉及
    **取值范围**：
    - DESC：降序
    - ASC：升序
    **默认取值**：
    DESC
  --user_id
    optional    string    query    **参数解释**：
    用户名
    **约束限制**：
    不涉及
    **取值范围**：
    长度[0,256]
    **默认取值**：
    0
  --visibility
    optional    string    query    **参数解释**：
    可见性
    **约束限制**：
    不涉及
    **取值范围**：
    PUBLIC, PRIVATE
    **默认取值**：
    无
```

## 请求示例

1. 执行 `hcloud OptVerse ListAlgorithms/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse ListAlgorithms/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_time_end": 1,
    "create_time_start": 1,
    "id": "value",
    "lang": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order": "value",
    "user_id": "value",
    "visibility": "value"
  }
}
```

```bash
hcloud OptVerse ListAlgorithms/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  meta_info.cost_time
    integer    **参数解释**：
    请求用时。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,9999999999999]。
    **默认取值**：
    不涉及
  meta_info.current_time
    integer    **参数解释**：
    请求结束时间。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,9999999999999]。
    **默认取值**：
    不涉及
  payload.list.[N]
    array<object>    **参数解释**：
    返回信息列表中单个元素。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及
  payload.page_info.offset
    integer    **参数解释**：
    偏移量。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,100000000]。
    **默认取值**：
    不涉及
  payload.page_info.page_size
    integer    **参数解释**：
    每条页数。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,10000]。
    **默认取值**：
    不涉及
  payload.page_info.total
    integer    **参数解释**：
    总条目数。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,100000000]。
    **默认取值**：
    不涉及
  payload.item
    string    **参数解释**：
    返回对象信息。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_info": {
    "current_time": 1773051511775
  },
  "payload": {
    "list": [
      {
        "build_command": "build_command",
        "content_update_at": 0,
        "create_at": 0,
        "description": "测试描述",
        "env": "env",
        "id": "test_algorithm_id",
        "lang": "c++",
        "meta_update_at": 0,
        "name": "algorithm_name",
        "project_id": "test_project_id",
        "user_id": "test_user_id",
        "user_name": "user_name"
      }
    ],
    "page_info": {
      "offset": 0,
      "page_size": 10,
      "total": 2
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{}
```
### 错误响应示例（HTTP 500）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
