# ListEntityMetric

该接口用于查询BCS组织的监控数据列表。

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/blockchains/{{blockchain_id}}/entity/metric/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --blockchain_id
    required    string    path    区块链服务id [目前不支持IEF实例](tag:hasief)
  --type
    required    string    body    实体类型，[可选值如下:
    org(节点组织),
    plugin(插件)]
    默认为org
  --entity_name
    optional    string    body    具体实体的名称
```

## 请求示例

```bash
hcloud BCS ListEntityMetric --cli-profile=profileName --project_id=value --blockchain_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metrics.[N].dimensions.[N].name
    string    维度名称。
  metrics.[N].dimensions.[N].value
    string    维度取值。
  metrics.[N].values.[N].cpuUsage
    string    cpu使用率
  metrics.[N].values.[N].diskReadRate
    string    磁盘读取速率
  metrics.[N].values.[N].diskWriteRate
    string    磁盘写入速率
  metrics.[N].values.[N].memUsage
    string    物理内存使用率
  metrics.[N].values.[N].recvBytesRate
    string    下行BPs
  metrics.[N].values.[N].sendBytesRate
    string    上行BPs
  metrics.[N].values.[N].filesystemUsage
    string    文件系统使用率
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metrics": [
    {
      "dimensions": [
        {
          "name": "cluster",
          "value": "abc"
        }
      ],
      "values": [
        {
          "cpuUsage": "0.175",
          "diskReadRate": "0",
          "diskWriteRate": "0",
          "filesystemUsage": "9.344",
          "memUsage": "1.252",
          "recvBytesRate": "1703.617",
          "sendBytesRate": "2438.85"
        }
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4004024",
  "error_msg": "invalid org name input"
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
