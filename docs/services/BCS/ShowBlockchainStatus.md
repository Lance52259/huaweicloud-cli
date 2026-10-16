# ShowBlockchainStatus

查询指定服务实例创建状态

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/blockchains/{{blockchain_id}}/status`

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
hcloud BCS ShowBlockchainStatus --cli-profile=profileName --project_id=value --blockchain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bcs.start_time
    string    开始时间
  bcs.end_time
    string    结束时间
  bcs.status
    string    状态
  bcs.detail
    string    细节描述
  eip.start_time
    string    开始时间
  eip.end_time
    string    结束时间
  eip.status
    string    状态
  eip.detail
    string    细节描述
  sfs.start_time
    string    开始时间
  sfs.end_time
    string    结束时间
  sfs.status
    string    状态
  sfs.detail
    string    细节描述
  obs.start_time
    string    开始时间
  obs.end_time
    string    结束时间
  obs.status
    string    状态
  obs.detail
    string    细节描述
  kafka.start_time
    string    开始时间
  kafka.end_time
    string    结束时间
  kafka.status
    string    状态
  kafka.detail
    string    细节描述
  cce.cluster.start_time
    string    开始时间
  cce.cluster.end_time
    string    结束时间
  cce.cluster.status
    string    状态
  cce.cluster.detail
    string    细节描述
  cce.network.start_time
    string    开始时间
  cce.network.end_time
    string    结束时间
  cce.network.status
    string    状态
  cce.network.detail
    string    细节描述
  cce.security_group.start_time
    string    开始时间
  cce.security_group.end_time
    string    结束时间
  cce.security_group.status
    string    状态
  cce.security_group.detail
    string    细节描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bcs": {
    "detail": "",
    "end_time": "2020-10-15T18:25:53.552512674+08:00",
    "start_time": "2020-10-15T18:24:48.658236618+08:00",
    "status": "finished"
  },
  "eip": {
    "detail": "",
    "end_time": "2020-10-15T18:24:33.810699517+08:00",
    "start_time": "2020-10-15T18:24:31.957780831+08:00",
    "status": "finished"
  },
  "sfs": {
    "detail": "",
    "end_time": "2020-10-15T18:24:48.611812564+08:00",
    "start_time": "2020-10-15T18:24:31.957781285+08:00",
    "status": "finished"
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
