# BatchCreateWos

导入工单

- 云服务：CraftArtsIPDCenter（CraftArtsIPDCenter）
- 接口版本：v1
- 请求方式：`POST /wom/openapi/v1/wos/batch-create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --[N]
    optional    array<string>    body    工单信息
```

## 请求示例

1. 执行 `hcloud CraftArtsIPDCenter BatchCreateWos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CraftArtsIPDCenter BatchCreateWos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json

```

```bash
hcloud CraftArtsIPDCenter BatchCreateWos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N]
    array<string>    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    "1"
  ],
  "i18n": null,
  "message": "success",
  "status": "200"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IDT.0604xxxx",
  "error_msg": "xxx does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IDT.0604xxxx",
  "error_msg": "xxx does not exist"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
