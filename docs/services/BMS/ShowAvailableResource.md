# ShowAvailableResource

查询可用资源

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/baremetalservers/available_resource`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    required    array<string>    query    -
  --check_limit
    optional    array<string>    query    -
  --dec_project_id
    optional    array<string>    query    -
  --expectation
    optional    array<string>    query    -
  --flavor_id
    optional    array<string>    query    -
  --resource_type
    optional    array<string>    query    -
```

## 请求示例

1. 执行 `hcloud BMS ShowAvailableResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BMS ShowAvailableResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": [
      "value1"
    ],
    "check_limit": [
      "value1"
    ],
    "dec_project_id": [
      "value1"
    ],
    "expectation": [
      "value1"
    ],
    "flavor_id": [
      "value1"
    ],
    "resource_type": [
      "value1"
    ]
  }
}
```

```bash
hcloud BMS ShowAvailableResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  available_resource.[N].availability_zone
    string    -
  available_resource.[N].flavors.[N].flavor_id
    string    -
  available_resource.[N].flavors.[N].count
    integer    -
  available_resource.[N].flavors.[N].status
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
