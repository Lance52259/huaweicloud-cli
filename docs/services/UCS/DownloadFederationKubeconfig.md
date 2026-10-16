# DownloadFederationKubeconfig

舰队开通联邦并且创建网络连接之后，可以使用此接口下载联邦的kubeconfig

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/clustergroups/{{clustergroupid}}/kubeconfig`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clustergroupid
    required    string    path    舰队id
  --duration
    required    integer    body    kubeconfig中证书的有效期
```

## 请求示例

```bash
hcloud UCS DownloadFederationKubeconfig --cli-profile=profileName --clustergroupid=value --duration=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  kind
    string    API类型，固定值“Config”，该值不可修改
  apiVersion
    string    API版本，固定值“v1”，该值不可修改
  clusters.[N].name
    string    集群名称
  clusters.[N].cluster.server
    string    服务器地址
  clusters.[N].cluster.certificate-authority-data
    string    证书授权数据
  clusters.[N].cluster.insecure-skip-tls-verify
    string    不校验服务端证书
  users.[N].name
    string    用户名
  users.[N].user.client-certificate-data
    string    客户端证书
  users.[N].user.client-key-data
    string    包含来自TLS客户端密钥文件的PEM编码数据
  users.[N].user.token
    string    身份验证令牌
  contexts.[N].name
    string    上下文的名称
  contexts.[N].context.cluster
    string    上下文cluster信息
  contexts.[N].context.user
    string    上下文user信息
  current-context
    string    当前上下文
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "apiVersion": "v1",
  "clusters": [
    {
      "cluster": {
        "certificate-authority-data": "",
        "server": "https://ip:port"
      },
      "name": "cluster-demo"
    }
  ],
  "contexts": [
    {
      "context": {
        "cluster": "cluster-demo",
        "user": "user"
      },
      "name": "demo"
    }
  ],
  "current-context": "demo",
  "kind": "Config",
  "users": [
    {
      "name": "user",
      "user": {
        "client-certificate-data": "",
        "client-key-data": "",
        "token": ""
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
