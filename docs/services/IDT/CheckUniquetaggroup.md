# CheckUniquetaggroup

根据对象的唯一键校验唯一性

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/taggroup/checkunique`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --applicationId
    optional    string    body    应用ID
  --params.id
    optional    integer    body    ID
  --params.key
    optional    string    body    KEY
  --params.parentNodeId
    optional    integer    body    父节点ID
  --params.value
    optional    string    body    VALUE
```

## 请求示例

1. 执行 `hcloud IDT CheckUniquetaggroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT CheckUniquetaggroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "id": 1,
      "key": "value",
      "parentNodeId": 1,
      "value": "value"
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT CheckUniquetaggroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  exist
    boolean    是否存在
  id
    integer    ID
  key
    string    KEY
  value
    string    VALUE
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "exist": true,
  "id": 0,
  "key": "string",
  "value": "string"
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
