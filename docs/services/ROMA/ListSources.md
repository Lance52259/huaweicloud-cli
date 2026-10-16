# ListSources

查询源数据源列表

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/rules/{{rule_id}}/sources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --rule_id
    required    string    path    规则ID
  --limit
    optional    integer    query    每页显示条目数量，最大数量999，超过999后只返回999
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
```

## 请求示例

1. 执行 `hcloud ROMA ListSources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListSources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "rule_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud ROMA ListSources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本次返回数量
  items.[N].source_id
    integer    源数据源ID
  items.[N].product_id
    integer    产品ID
  items.[N].device_id
    integer    设备ID，不填为全部设备
  items.[N].topic
    string    主题，当设备ID为空时为产品级主题，设备ID不为空时为设备级主题
  items.[N].device_name
    string    设备名称
  items.[N].product_name
    string    产品名称
  items.[N].is_base64
    integer    是否payload使用base64，0-是 1-否
  items.[N].contain_device_info
    integer    是否包含设备信息，0-是，1-否
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
