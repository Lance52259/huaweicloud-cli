# ListActiveActiveDomains

查询双活域。双活域由本端存储设备、远端存储设备组成，通过双活域，应用服务器可以实现跨站点的数据访问。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/active-domains`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud SDRS ListActiveActiveDomains --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domains.[N].id
    string    双活域ID。
  domains.[N].name
    string    双活域名称。
  domains.[N].description
    string    双活域描述。
  domains.[N].sold_out
    boolean    表示该双活域下的资源是否售罄。
  domains.[N].local_replication_cluster.availability_zone
    string    可用区名称。
  domains.[N].remote_replication_cluster.availability_zone
    string    可用区名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domains": [
    {
      "description": "my domain",
      "id": "fb4bb8e3-a574-4437-a156-78c916aeea4d",
      "local_replication_cluster": {
        "availability_zone": "cn-north-1a"
      },
      "name": "ActiveactiveDomain",
      "remote_replication_cluster": {
        "availability_zone": "cn-north-1b"
      },
      "sold_out": false
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
