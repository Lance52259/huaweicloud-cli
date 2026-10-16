# ShowBlockchainNodes

查询指定服务实例节点信息

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/blockchains/{{blockchain_id}}/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --blockchain_id
    required    string    path    blockchainID
```

## 请求示例

```bash
hcloud BCS ShowBlockchainNodes --cli-profile=profileName --project_id=value --blockchain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  node_orgs.{*}.org_msp_id
    string    组织MSP标识
  node_orgs.{*}.org_domain
    string    组织域名
  node_orgs.{*}.peers.{*}.ip_port
    string    节点EIP信息
  node_orgs.{*}.peers.{*}.channels.[N]
    array<string>    节点所在通道数组
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "node_orgs": {
    "organization": {
      "org_domain": "peer-328000cb35d8971e0b0388f6182f95eaa4100784.default.svc.cluster.local",
      "org_msp_id": "328000cb35d8971e0b0388f6182f95eaa4100784MSP",
      "peers": {
        "peer-328000cb35d8971e0b0388f6182f95eaa4100784-0": {
          "channels": [
            "channel"
          ],
          "ip_port": "100.93.3.32:30605"
        },
        "peer-328000cb35d8971e0b0388f6182f95eaa4100784-1": {
          "channels": [
            "channel"
          ],
          "ip_port": "100.93.3.32:30606"
        }
      }
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4006005",
  "error_msg": "keyType error, keyType: blok not supported"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "BCS.4010401",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "BCS.4030403",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "BCS.4040404",
  "error_msg": "Not Found:the url is not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCS.5000500",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
