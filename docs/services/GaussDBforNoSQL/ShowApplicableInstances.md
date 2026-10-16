# ShowApplicableInstances

查询参数模板可应用的实例列表。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations/{{config_id}}/applicable-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_id
    required    string    path    参数模板id
  --instance_id
    optional    string    query    **参数解释：**
    实例ID，支持模糊搜索。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --instance_name
    optional    string    query    **参数解释：**
    实例名称，支持模糊搜索。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --limit
    optional    integer    query    查询个数上限值。
      - 取值范围: 1~100。
      - 不传该参数时，默认查询前100条信息。
  --offset
    optional    integer    query    索引位置，偏移量。
    
    从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）。
    
    取值必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ShowApplicableInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ShowApplicableInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "config_id": "value",
    "project_id": "value"
  },
  "query": {
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforNoSQL ShowApplicableInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    实例ID。
  instances.[N].name
    string    实例名称。
  count
    integer    应用参数的实例数量限制。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1000,
  "instances": [
    {
      "id": "f38e203908bd4fae82714e88f12600f6in06",
      "name": "nosql-002A-shishuhao-0831"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
