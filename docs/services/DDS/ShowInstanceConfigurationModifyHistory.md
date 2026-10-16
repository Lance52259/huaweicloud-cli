# ShowInstanceConfigurationModifyHistory

查询实例参数的修改历史。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/configuration-histories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --entity_id
    required    string    query    实例ID或组ID或节点ID。可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --limit
    optional    integer    query    查询个数上限值。
    - 取值范围: 1~100。
    - 不传该参数时，默认查询前100条信息。
  --offset
    optional    integer    query    索引位置，偏移量。
    
    从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）。 取值必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud DDS ShowInstanceConfigurationModifyHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ShowInstanceConfigurationModifyHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "entity_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DDS ShowInstanceConfigurationModifyHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  histories.[N].parameter_name
    string    参数名称。
  histories.[N].old_value
    string    修改前的值。
  histories.[N].new_value
    string    修改后的值。
  histories.[N].update_result
    string    更新结果。
  histories.[N].applied
    boolean    是否被应用。
    - true: 已被应用。
    - false: 未被应用。
  histories.[N].updated_at
    string    修改时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  histories.[N].applied_at
    string    应用时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histories": [
    {
      "applied": true,
      "applied_at": "2022-06-07T09:25:45+0000",
      "new_value": "350",
      "old_value": "500",
      "parameter_name": "rateLimit.mbps",
      "update_result": "SUCCESS",
      "updated_at": "2022-06-07T09:25:45+0000"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
