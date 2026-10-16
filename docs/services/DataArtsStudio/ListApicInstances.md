# ListApicInstances

获取网关实例(专享版)。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service/apigw/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --apig_type
    required    string    query    网关类型。
  --limit
    optional    integer    query    limit。
  --offset
    optional    integer    query    offset。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListApicInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListApicInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "apig_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio ListApicInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  gateway_instances.[N].instance_id
    string    网关实例编号
  gateway_instances.[N].instance_name
    string    网关实例名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "gateway_instances": [
    {
      "instance_id": "0ca3311f5dc941b7b3d1950d1682b646",
      "instance_name": "apigw_test_001"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
