# CancelContract

终止合约

- 云服务：EDS（EDS）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/contracts/{{contract_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connector_id
    required    string    path    连接器ID,指定数据交换平台下连接器的ID
  --contract_id
    required    string    path    合约ID,解除合约
  --instance_id
    required    string    path    实例ID,开通的数据交换平台实例ID
```

## 请求示例

```bash
hcloud EDS CancelContract --cli-profile=profileName --project_id=value --connector_id=value --contract_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  contract_id
    string    合约ID
  contract_name
    string    合约名称
  result_code
    string    合约操作结果返回码
  result_description
    string    合约操作结果描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "contract_id": "string",
  "contract_name": "string",
  "result_code": "string",
  "result_description": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
