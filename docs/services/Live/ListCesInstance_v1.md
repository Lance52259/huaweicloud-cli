# ListCesInstance

新增实例查询API

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/ott/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必填，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必填，请求的发生时间。
  --namespace
    required    string    body    命名空间
  --query.[N].dim_name
    required    string    body    维度名称
  --limit
    optional    integer    body    查询限制
  --query.[N].id
    optional    string    body    维度id
  --start
    optional    integer    body    查询开始偏移
```

## 请求示例

1. 执行 `hcloud Live ListCesInstance/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListCesInstance/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "limit": 1,
    "namespace": "value",
    "query": [
      {
        "dim_name": "value",
        "id": "value"
      }
    ],
    "start": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live ListCesInstance/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].medialive_mpc.id
    string    频道id
  instances.[N].medialive_mpc.name
    string    频道名
  instances.[N].pipeline.id
    string    pipeline id
  instances.[N].pipeline.name
    string    pipeline name
  instances.[N].audio.id
    string    频道id
  instances.[N].audio.name
    string    频道name
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    "string"
  ],
  "total": 5
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
