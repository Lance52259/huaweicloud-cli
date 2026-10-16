# BatchCreateWoInstantiations

批量实例化工单

- 云服务：CraftArtsIPDCenter（CraftArtsIPDCenter）
- 接口版本：v1
- 请求方式：`POST /wom/openapi/v1/wos/batch-instantiate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --[N]
    optional    array<string>    body    -
```

## 请求示例

1. 执行 `hcloud CraftArtsIPDCenter BatchCreateWoInstantiations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CraftArtsIPDCenter BatchCreateWoInstantiations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json

```

```bash
hcloud CraftArtsIPDCenter BatchCreateWoInstantiations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    响应状态
  message
    string    响应信息
  data
    object    返回结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": 1,
  "i18n": null,
  "message": "success",
  "status": "200"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IDT.06031001",
  "error_msg": "{0} is required and cannot be empty."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "data": null,
  "i18n": "",
  "message": "API执行异常",
  "status": "500"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
