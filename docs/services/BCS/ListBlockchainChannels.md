# ListBlockchainChannels

查询指定服务实例通道信息

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/blockchains/{{blockchain_id}}/channels`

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
hcloud BCS ListBlockchainChannels --cli-profile=profileName --project_id=value --blockchain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  channels.[N].name
    string    通道名
  channels.[N].description
    string    通道细节描述
  channels.[N].create_time
    string    通道创建时间
  channels.[N].consensus
    string    共识策略
  channels.[N].peers.{*}.[N]
    array<string>    key:组织名，value:节点名称列表
  channels.[N].consensusNodes.{*}.[N]
    array<string>    key:组织名，value:节点名称列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "channels": [
    {
      "consensus": "etcdraft",
      "consensusNodes": {
        "organization": [
          "peer-328000cb35d8971e0b0388f6182f95eaa4100784-0"
        ]
      },
      "create_time": "2020-10-15T10:24:51Z",
      "description": "",
      "name": "channel",
      "peers": {
        "organization": [
          "peer-328000cb35d8971e0b0388f6182f95eaa4100784-0",
          "peer-328000cb35d8971e0b0388f6182f95eaa4100784-1"
        ]
      }
    }
  ]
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
