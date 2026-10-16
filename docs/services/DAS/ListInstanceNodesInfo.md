# ListInstanceNodesInfo

获取单个实例节点信息

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instance/nodes-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --datastore_type
    required    string    query    数据库类型
  --instance_id
    required    string    query    实例ID
```

## 请求示例

```bash
hcloud DAS ListInstanceNodesInfo --cli-profile=profileName --project_id=value --datastore_type=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例ID
  instance_name
    string    实例名称
  instance_nodes.[N].id
    string    节点ID
  instance_nodes.[N].name
    string    节点名
  instance_nodes.[N].role
    string    节点角色
  instance_nodes.[N].status
    string    节点状态
  instance_nodes.[N].type
    string    节点类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "5c59fa7d6f09456b947f32922f9aeda1in01",
  "instance_name": "DAS-MYSQL-AT",
  "instance_nodes": [
    {
      "id": "09ab88b8a12340569ac056af284011d9no01",
      "name": "DAS-MYSQL-AT_node0",
      "role": "master",
      "status": "normal",
      "type": "master"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
