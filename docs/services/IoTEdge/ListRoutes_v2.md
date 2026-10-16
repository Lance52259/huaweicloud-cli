# ListRoutes

用户在指定边缘节点上查询边缘路由列表

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/routes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
  --parsed
    optional    boolean    query    是否解析路由
```

## 请求示例

```bash
hcloud IoTEdge ListRoutes/v2 --cli-profile=profileName --project_id=value --edge_node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  routes.[N].route_id
    string    路由ID，节点下唯一
  routes.[N].input_module_id
    string    输入点所在模块的模块ID
  routes.[N].output_module_id
    string    输出点所在模块的模块ID
  routes.[N].input
    string    输入点名称
  routes.[N].output
    string    输出点名称
  routes.[N].sql
    string    sql參數
  routes.[N].available
    boolean    是否可用
  routes.[N].type
    string    路由类型：standard|customized
  update_time
    string    最后一次修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "routes": [
    {
      "available": true,
      "input": "string",
      "input_module_id": "string",
      "output": "string",
      "output_module_id": "string",
      "route_id": "string",
      "sql": "string"
    }
  ],
  "update_time": "2020-05-28T11:31:29.740Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
