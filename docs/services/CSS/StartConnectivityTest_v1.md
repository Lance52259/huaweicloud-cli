# StartConnectivityTest

该接口用于连通性测试。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/checkconnection`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待测试的集群ID。
  --address_and_ports.[N].address
    required    string    body    IP地址或域名。
  --address_and_ports.[N].port
    optional    integer    body    端口号。
```

## 请求示例

```bash
hcloud CSS StartConnectivityTest/v1 --cli-profile=profileName --project_id=value --cluster_id=value --address_and_ports.[N].address=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].address
    string    IP地址或域名。
  result.[N].port
    integer    端口号。
  result.[N].status
    integer    测试结果。
    - 1：表示连接成功。
    - 0：表示地址不可达。
    - 2：表示端口不可达。
    - 3：表示域名无法解析。
    - -2：表示位置错误。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "address": "10.0.0.83",
      "port": "9200",
      "status": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
