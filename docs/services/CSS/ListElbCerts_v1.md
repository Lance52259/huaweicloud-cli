# ListElbCerts

该接口用于查询证书列表。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/elb/certificates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待查询的集群ID。
```

## 请求示例

```bash
hcloud CSS ListElbCerts/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  certificates.[N].id
    string    证书ID。
  certificates.[N].name
    string    证书名称。
  certificates.[N].type
    string    SL证书的类型。分为服务器证书(server)、CA证书(client)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificates": [
    {
      "id": "8c415d2e2f4c4fdbbfc9c21c98d7832b",
      "name": "server1",
      "type": "server"
    },
    {
      "id": "8c415d2e2f4c4fdbbfc9c21c98d7832b",
      "name": "ca1",
      "type": "client"
    },
    {
      "id": "8c415d2e2f4c4fdbbfc9c21c98d7832b",
      "name": "server-css",
      "type": "server"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
