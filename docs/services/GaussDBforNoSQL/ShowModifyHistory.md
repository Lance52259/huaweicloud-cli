# ShowModifyHistory

查询指定实例的参数组修改历史记录，支持分页查询，支持参数搜索。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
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
    required    string    path    **参数解释：**
    实例ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    查询个数上限值。
    **约束限制：**
    不涉及。
    **取值范围：**
    1~100。
    **默认取值：**
    100。不传该参数时，默认查询前100条信息。
  --offset
    optional    integer    query    **参数解释：**
    索引位置，偏移量。
    从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）。
    **约束限制：**
    取值必须为数字，不能为负数。
    **取值范围：**
    非负整数。
    **默认取值：**
    0
  --parameter_name
    optional    string    query    **参数解释：**
    参数名称，支持模糊查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ShowModifyHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ShowModifyHistory --skeleton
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
    "offset": 1,
    "parameter_name": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ShowModifyHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  histories.[N].parameter_name
    string    **参数解释：**
    参数名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  histories.[N].old_value
    string    **参数解释：**
    参数旧值。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  histories.[N].new_value
    string    **参数解释：**
    参数新值。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  histories.[N].update_result
    string    **参数解释：**
    更新结果。
    **约束限制：**
    不涉及。
    **取值范围：**
    - SUCCESS：成功。
    - FAILED：失败。
    **默认取值：**
    不涉及。
  histories.[N].applied
    boolean    **参数解释：**
    是否生效。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true:已生效。
    - false:未生效。
    **默认取值：**
    不涉及。
  histories.[N].updated_at
    string    **参数解释：**
    更新时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    格式为"yyyy-MM-ddTHH:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **默认取值：**
    不涉及。
  histories.[N].applied_at
    string    **参数解释：**
    生效时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    格式为"yyyy-MM-ddTHH:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **默认取值：**
    不涉及。
  total_count
    integer    **参数解释：**
    参数修改历史记录总条数。
    **约束限制：**
    默认返回参数历史修改记录总条数。若为参数名搜索，返回符合要求的记录总条数。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histories": [
    {
      "applied": true,
      "applied_at": "2022-09-20T11:17:04+0000",
      "new_value": "500",
      "old_value": "600",
      "parameter_name": "mongos.connPoolMaxShardedConnsPerHost",
      "update_result": "FAILED",
      "updated_at": "2022-09-20T11:17:04+0000"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
