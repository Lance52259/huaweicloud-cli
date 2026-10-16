# ListIaConfigs

查询南向3rdIA配置项列表

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-nodes/{{node_id}}/ias/{{ia_id}}/configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ia_id
    required    string    path    边侧第三方应用的模块ID
  --node_id
    required    string    path    边缘节点ID
  --limit
    optional    integer    query    每页记录数，取值范围为非负整数，默认值为10
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

1. 执行 `hcloud IoTEdge ListIaConfigs/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge ListIaConfigs/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "ia_id": "value",
    "node_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud IoTEdge ListIaConfigs/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configs.[N].id
    string    配置ID
  configs.[N].name
    string    配置项名称
  configs.[N].value
    string    配置项详情
  configs.[N].description
    string    配置项描述
  configs.[N].version
    integer    版本号
  configs.[N].state
    string    下发状态
  configs.[N].create_time
    string    创建时间
  configs.[N].update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configs": [
    {
      "create_time": "2020-05-28T11:31:29.740Z",
      "description": "这是一个配置项",
      "id": "config1",
      "name": "配置项1",
      "state": "SUCCESS",
      "update_time": "2020-05-28T11:31:29.740Z",
      "value": "配置项详情1",
      "version": 1603694409089
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
