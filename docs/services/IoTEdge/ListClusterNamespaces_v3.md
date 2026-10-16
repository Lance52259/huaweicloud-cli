# ListClusterNamespaces

应用服务器可调用此接口查询命名空间列表。

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/clusters/{{cluster_id}}/namespaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    边缘集群ID
```

## 请求示例

```bash
hcloud IoTEdge ListClusterNamespaces/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  namespaces.[N].name
    string    命名空间详情
  namespaces.[N].create_time
    string    创建时间
  namespaces.[N].labels.{*}
    string    map类型，key为string,value为string
  namespaces.[N].status
    string    命名空间状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "namespaces": [
    {
      "create_time": "string",
      "labels": {},
      "name": "string",
      "status": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
