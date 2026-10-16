# ListAgentDimensionInfo

根据ECS/BMS资源ID及特殊维度值(仅支持磁盘、挂载点、进程、显卡、RAID控制器)查询该特殊维度对应的原始维度值；其他维度无需调用该接口

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/agent-dimensions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    资源ID，如：4270ff17-aba3-4138-89fa-820594c39755。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符串长度为36。
    **默认取值**：
    不涉及。
  --dim_name
    required    string    query    **参数解释**：
    维度名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举类型，mount_point:挂载点，disk:磁盘，proc:进程，gpu:显卡，raid:RAID控制器。
    **默认取值**：
    不涉及。
  --dim_value
    optional    string    query    **参数解释**：
    维度值(建议：同一个instance_id下相同dim_value对应的原始维度值origin_value是一样的，无需多次调用，建议根据instance_id + dim_value作为key进行缓存重复使用)。
    **约束限制**：
    不涉及。 
    **取值范围**：
    32位字符串，如：2e84018fc8b4484b94e89aae212fe615。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    最小值为1，最大值为1000。
    **默认取值**：
    1000
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量。
    **约束限制**：
    不涉及。
    **取值范围**：
    最小值为0，最大值为2147483647。
    **默认取值**：
    0
```

## 请求示例

1. 执行 `hcloud CES ListAgentDimensionInfo/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListAgentDimensionInfo/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "dim_name": "value",
    "dim_value": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CES ListAgentDimensionInfo/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dimensions.[N].name
    string    **参数解释**：
    维度名称。
    **取值范围**：
    枚举类型，mount_point:挂载点，disk:磁盘，proc:进程，gpu:显卡，raid:RAID控制器。
  dimensions.[N].value
    string    **参数解释**：
    维度值。
    **取值范围**：
    字符串长度为32。
  dimensions.[N].origin_value
    string    **参数解释**：
    实际维度信息。
    **取值范围**
    字符串长度在 1 到 1024 之间。
  count
    integer    **参数解释**：
    维度信息总数。
    **取值范围**：
    整数，最小值为0，最大值为2147483647。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "dimensions": [
    {
      "name": "disk",
      "origin_value": "vda",
      "value": "2e84018fc8b4484b94e89aae212fe615"
    },
    {
      "name": "disk",
      "origin_value": "vdc",
      "value": "6a1b2de69eeb9a037ea23de6b529394d"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
