# PatchServiceV2

通过patch操作对服务进行更新。patch的格式可以参照json patch。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PATCH /v1/{{project_id}}/services/{{service_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-ModelArts-User-ID
    optional    string    header    委托Token校验workspace时需要填写user id。
  --service_id
    required    string    path    服务ID。
  --[N].op
    optional    string    body    操作类型，目前仅支持replace，代表值替换操作。
  --[N].path
    optional    string    body    操作路径，符合标准的Json PATCH格式，代表以服务详情的Json返回体为基准，想要执行替换的值的目标路径（Json PATH）。当前支持且仅支持对模型相关所有参数的替换更新，因此前缀固定为“/config/”。例如，当期望更新第一个模型中的实例数量，则路径为“/config/0/instance_count”。
  --[N].value
    optional    string    body    替换的目标值。
```

## 请求示例

1. 执行 `hcloud ModelArts PatchServiceV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts PatchServiceV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "op": "value",
    "path": "value",
    "value": "value"
  },
  "path": {
    "project_id": "value",
    "service_id": "value"
  }
}
```

```bash
hcloud ModelArts PatchServiceV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  update_time
    string    本次更新时间，仅触发服务配置升级时会返回，比如修改config参数，可根据此时间从服务更新记录中过滤出此次的更新结果；修改描述或启停服务不会返回此参数。
  resource_ids
    string    更新的资源ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resource_ids": [
    "INF-ae2aa85ce2a3fcac-1700530937033",
    "INF-ae2aa85ca9542b46-1700530937026"
  ],
  "update_time": 1700625410586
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
