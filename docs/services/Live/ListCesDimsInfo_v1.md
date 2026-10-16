# ListCesDimsInfo

新增维度配置信息查询API

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/ott/dims-info`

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
    required    string    query    命名空间，如 SYS.LIVE，与服务上报指标时使用的namespace一致。
```

## 请求示例

1. 执行 `hcloud Live ListCesDimsInfo/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListCesDimsInfo/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "namespace": "value"
  }
}
```

```bash
hcloud Live ListCesDimsInfo/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  query.medialive_mpc.params.[N]
    array<string>    查询参数
  query.medialive_mpc.display.id.zh-cn
    string    中文名称
  query.medialive_mpc.display.id.en-us
    string    英文名称
  query.pipeline.params.[N]
    array<string>    查询参数
  query.pipeline.display.id.zh-cn
    string    中文名称
  query.pipeline.display.id.en-us
    string    英文名称
  query.audio.params.[N]
    array<string>    查询参数
  query.audio.display.id.zh-cn
    string    中文名称
  query.audio.display.id.en-us
    string    英文名称
  query.medialive_cdn.params.[N]
    array<string>    查询参数
  query.medialive_cdn.display.id.zh-cn
    string    中文名称
  query.medialive_cdn.display.id.en-us
    string    英文名称
  query.medialive_package.params.[N]
    array<string>    查询参数
  query.medialive_package.display.id.zh-cn
    string    中文名称
  query.medialive_package.display.id.en-us
    string    英文名称
  query.medialive_connect.params.[N]
    array<string>    查询参数
  query.medialive_connect.display.id.zh-cn
    string    中文名称
  query.medialive_connect.display.id.en-us
    string    英文名称
  query.medialive_tailor.params.[N]
    array<string>    查询参数
  query.medialive_tailor.display.id.zh-cn
    string    中文名称
  query.medialive_tailor.display.id.en-us
    string    英文名称
  query.region.params.[N]
    array<string>    查询参数
  query.region.display.id.zh-cn
    string    中文名称
  query.region.display.id.en-us
    string    英文名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "query": "string"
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
