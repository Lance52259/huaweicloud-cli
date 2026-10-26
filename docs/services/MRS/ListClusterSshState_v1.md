# ListClusterSshState

查询集群节点授权状态

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`GET /v1/cluster/{{cluster_id}}/ssh`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --cluster_id
    required    string    path    集群ID
```

## 请求示例

```bash
hcloud MRS ListClusterSshState/v1 --cli-profile=profileName --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sshOpsStat
    number    查询指定集群节点授权状态
    - -1：未开启集群节点授权
    - 0：开启集群节点授权失败
    - 1：正在开启集群节点授权
    - 2：已开启集群节点授权
    - 3：集群节点授权即将失效状态
    - 4：集群节点授权已失效状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sshOpsStat": -1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
