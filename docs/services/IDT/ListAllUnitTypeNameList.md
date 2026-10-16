# ListAllUnitTypeNameList

根据对象入参查询单位类型列表

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/UnitType/queryAllUnitTypeNameList`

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
  --params
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud IDT ListAllUnitTypeNameList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ListAllUnitTypeNameList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": "value"
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT ListAllUnitTypeNameList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].businessCode
    string    业务编码
  [N].disableFlag
    boolean    生效
  [N].id
    string    ID
  [N].name
    string    名称
  [N].unitGbFlag
    boolean    unitGbFlag
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "businessCode": "string",
    "disableFlag": true,
    "id": "string",
    "name": "string",
    "unitGbFlag": true
  }
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
