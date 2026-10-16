# ShowPrice

获取技术栈计费信息

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`GET /v2/stacks/price`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CloudIDE ShowPrice --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  prices.[N].arch
    string    cpu架构 x86|arm
  prices.[N].price
    number    价格
  prices.[N].size
    string    规格。
    类型为'storage'时，size值可以为5GB，10GB，20GB。
    类型为'cpuMemory'时，arch为'x86'，size值可以为1U1G，2U4G，4U8G；arch为'arm'，size值可以为4U8G。
  prices.[N].type
    string    类型。目前可以取值storage，cpuMemory
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "prices": [
    {
      "arch": "x86",
      "price": 0.8,
      "size": "1U1G",
      "type": "cpuMemory"
    },
    {
      "arch": "x86",
      "price": 3.5,
      "size": "2U4G",
      "type": "cpuMemory"
    },
    {
      "arch": "x86",
      "price": 0.0049,
      "size": "5GB",
      "type": "storage"
    },
    {
      "arch": "x86",
      "price": 0.0098,
      "size": "10GB",
      "type": "storage"
    },
    {
      "arch": "x86",
      "price": 0.0196,
      "size": "20GB",
      "type": "storage"
    },
    {
      "arch": "arm",
      "price": 0,
      "size": "4U8G",
      "type": "cpuMemory"
    },
    {
      "arch": "arm",
      "price": 0,
      "size": "20GB",
      "type": "storage"
    },
    {
      "arch": "arm",
      "price": 0,
      "size": "10GB",
      "type": "storage"
    },
    {
      "arch": "arm",
      "price": 0,
      "size": "5GB",
      "type": "storage"
    }
  ],
  "status": "success"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 406）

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
