# ListObsObjects

查询OBS对象列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/obs/objects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --bucket_name
    required    string    query    OBS桶名
  --marker
    required    string    query    起始对象名称
  --max_keys
    required    integer    query    最大对象数量
  --prefix
    required    string    query    对象前缀
```

## 请求示例

1. 执行 `hcloud DAS ListObsObjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListObsObjects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "bucket_name": "value",
    "marker": "value",
    "max_keys": 1,
    "prefix": "value"
  }
}
```

```bash
hcloud DAS ListObsObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bucket_name
    string    桶名称
  marker
    string    当前页marker
  next_marker
    string    下一页marker
  common_prefixes.[N]
    array<string>    文件夹列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
