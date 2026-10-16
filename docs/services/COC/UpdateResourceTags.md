# UpdateResourceTags

更新资源标签。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/script/{{resource_type}}/{{resource_id}}/tags/update`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_id
    required    string    path    资源id。
  --resource_type
    required    string    path    资源类型：
    - coc:script
  --tags.[N].key
    optional    string    body    标签的key。
  --tags.[N].value
    optional    string    body    标签的value。
```

## 请求示例

1. 执行 `hcloud COC UpdateResourceTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateResourceTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud COC UpdateResourceTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    更新脚本指定的资源标签，系统返回的脚本ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "SC2023102521xxxxxxxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
