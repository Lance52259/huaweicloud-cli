# ShowDasCloudDbaPrice

开通配额询价

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/clouddba/inquiry-price`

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
hcloud DAS ShowDasCloudDbaPrice --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  base_price
    number    基础费用
  original_base_price
    number    基础费用-原价
  storage_price
    number    存储费用
  original_storage_price
    number    存储费用-原价
  dump_price
    number    转储费用
  original_dump_price
    number    转储费用-原价
  measure_id
    integer    度量单位标识,1:元
  currency
    string    币种，比如CNY
  configure_price
    number    配置费用-当前为0
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "base_price": 0,
  "configure_price": 0,
  "currency": "string",
  "dump_price": 0,
  "measure_id": 0,
  "original_base_price": 0,
  "original_dump_price": 0,
  "original_storage_price": 0,
  "storage_price": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
